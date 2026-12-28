// Package cache provides SQLite-backed caching for discovered CLI trees.
package cache

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure-Go sqlite driver (works with CGO_ENABLED=0)

	"github.com/aallbrig/treemand/cli/treemand/discovery"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

// Cache stores and retrieves discovered CLI trees.
type Cache struct {
	db *sql.DB
}

// Open opens (or creates) the cache database at dir/cache.db.
func Open(dir string) (*Cache, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}
	dbPath := filepath.Join(dir, "cache.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite3: %w", err)
	}
	c := &Cache{db: db}
	if err := c.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return c, nil
}

// Close closes the underlying database.
func (c *Cache) Close() error { return c.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS trees (
key       TEXT PRIMARY KEY,
cli       TEXT NOT NULL,
version   TEXT NOT NULL,
strategy  TEXT NOT NULL,
data      TEXT NOT NULL,
cached_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS latest (
request TEXT PRIMARY KEY,
key     TEXT NOT NULL
);
`

func (c *Cache) migrate() error {
	_, err := c.db.Exec(schema)
	return err
}

// cacheSchemaVersion is bumped whenever parsing logic changes significantly,
// forcing old cached entries to be ignored.
const cacheSchemaVersion = "v9"

// TreemandVersion is set by the cmd package at init time so the cache key
// includes the treemand binary version. This ensures parser improvements
// auto-invalidate stale entries on upgrade without a manual schema bump.
var TreemandVersion string

// Key produces a cache key from cli name, version string, and strategies list.
func Key(cli, version string, strategies []string) string {
	return KeyWith(cli, version, strategies, "")
}

// KeyWith is Key plus an extra discriminator for options that change the
// discovered tree (depth, stub threshold, preset).
func KeyWith(cli, version string, strategies []string, extra string) string {
	s := cli + "|" + version + "|" + strings.Join(strategies, ",") + "|" + cacheSchemaVersion + "|" + TreemandVersion
	if extra != "" {
		s += "|" + extra
	}
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h[:8])
}

// Why a lookup found no usable tree.
const (
	MissNoEntry       = "no entry"
	MissExpired       = "expired"
	MissBinaryChanged = "binary changed" // the entry is for another build of the CLI
)

// Get retrieves a cached tree. Returns nil, nil if not found or expired.
func (c *Cache) Get(key string, maxAge time.Duration) (*models.Node, error) {
	node, _, err := c.Lookup(key, "", maxAge)
	return node, err
}

// SetLatest records key as the newest entry for request: a Key made with no
// version, so it stays the same when the CLI's binary changes.
func (c *Cache) SetLatest(request, key string) error {
	_, err := c.db.Exec(`INSERT OR REPLACE INTO latest (request, key) VALUES (?,?)`, request, key)
	return err
}

// Lookup is Get, and says why there is no tree (one of the Miss constants).
// request is what SetLatest recorded the entry under.
func (c *Cache) Lookup(key, request string, maxAge time.Duration) (node *models.Node, miss string, err error) {
	row := c.db.QueryRow(`SELECT data, cached_at FROM trees WHERE key = ?`, key)
	var data string
	var cachedAt int64
	if err := row.Scan(&data, &cachedAt); err == sql.ErrNoRows {
		return nil, c.absence(key, request), nil
	} else if err != nil {
		return nil, MissNoEntry, err
	}
	if maxAge > 0 && time.Since(time.Unix(cachedAt, 0)) > maxAge {
		return nil, MissExpired, nil
	}
	if err := json.Unmarshal([]byte(data), &node); err != nil {
		return nil, MissNoEntry, err
	}
	return node, "", nil
}

// absence is why key has no entry: the CLI's binary changed when request's
// newest entry is still here under another key.
func (c *Cache) absence(key, request string) string {
	var n int
	err := c.db.QueryRow(`SELECT COUNT(*) FROM latest JOIN trees ON trees.key = latest.key
WHERE latest.request = ? AND latest.key <> ?`, request, key).Scan(&n)
	if err == nil && n > 0 {
		return MissBinaryChanged
	}
	return MissNoEntry
}

// Put stores a tree in the cache.
func (c *Cache) Put(key, cli, version, strategy string, node *models.Node) error {
	data, err := json.Marshal(node)
	if err != nil {
		return err
	}
	_, err = c.db.Exec(
		`INSERT OR REPLACE INTO trees (key, cli, version, strategy, data, cached_at) VALUES (?,?,?,?,?,?)`,
		key, cli, version, strategy, string(data), time.Now().Unix(),
	)
	return err
}

// UpdateTree replaces the tree of an existing entry, keeping its version and
// crawl time: subtrees discovered later (in the TUI) extend the cached tree
// without restarting its TTL. It reports whether an entry was updated.
func (c *Cache) UpdateTree(key string, node *models.Node) (bool, error) {
	data, err := json.Marshal(node)
	if err != nil {
		return false, err
	}
	res, err := c.db.Exec(`UPDATE trees SET data = ? WHERE key = ?`, string(data), key)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// Delete removes an entry from the cache.
func (c *Cache) Delete(key string) error {
	_, err := c.db.Exec(`DELETE FROM trees WHERE key = ?`, key)
	return err
}

// Clear removes all entries from the cache.
func (c *Cache) Clear() error {
	_, err := c.db.Exec(`DELETE FROM trees`)
	return err
}

// ClearCLI removes all cached entries for a specific CLI name and reports
// how many it removed.
func (c *Cache) ClearCLI(cli string) (int64, error) {
	res, err := c.db.Exec(`DELETE FROM trees WHERE cli = ?`, cli)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ListCLIs returns the names of all CLIs currently in the cache.
func (c *Cache) ListCLIs() ([]string, error) {
	rows, err := c.db.Query(`SELECT DISTINCT cli FROM trees ORDER BY cli`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// Entry holds display information for a cached tree entry.
type Entry struct {
	CLI       string
	Version   string
	Strategy  string
	CachedAt  time.Time
	SizeBytes int
}

// ListEntries returns all cache entries with metadata for display.
func (c *Cache) ListEntries() ([]Entry, error) {
	rows, err := c.db.Query(`
		SELECT cli, version, strategy, cached_at, length(data)
		FROM trees
		ORDER BY cli, cached_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []Entry
	for rows.Next() {
		var e Entry
		var ts int64
		if err := rows.Scan(&e.CLI, &e.Version, &e.Strategy, &ts, &e.SizeBytes); err != nil {
			return nil, err
		}
		e.CachedAt = time.Unix(ts, 0)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// VersionTimeout bounds `<cli> --version`. A cold run waits for the version
// before writing the cache, so a CLI whose --version never returns must not
// hang treemand.
const VersionTimeout = 5 * time.Second

// CLIVersion attempts to get the version string for a CLI by running <cli> --version.
func CLIVersion(cli string) string {
	ctx, cancel := context.WithTimeout(context.Background(), VersionTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, cli, "--version")
	cmd.WaitDelay = time.Second // don't wait on pipes held open by orphaned children
	cleanup, err := discovery.IsolateProbe(cmd, nil)
	if err != nil {
		return "unknown"
	}
	defer cleanup()
	out, err := cmd.CombinedOutput()
	if err != nil || len(out) == 0 {
		return "unknown"
	}
	line := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)[0]
	if len(line) > 64 {
		line = line[:64]
	}
	return line
}
