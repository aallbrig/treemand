package cache_test

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/aallbrig/treemand/cli/treemand/cache"
	"github.com/aallbrig/treemand/cli/treemand/models"
)

func TestLookup_saysWhyThereIsNoTree(t *testing.T) {
	dir := t.TempDir()
	c, err := cache.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	lookup := func(what, key, wantMiss string, maxAge time.Duration) {
		t.Helper()
		node, miss, err := c.Lookup(key, "request", maxAge)
		if err != nil || miss != wantMiss || (node != nil) != (wantMiss == "") {
			t.Errorf("%s: node %v, miss %q, err %v; want miss %q", what, node, miss, err, wantMiss)
		}
	}
	lookup("an empty cache", "build-1", cache.MissNoEntry, 0)

	if err := c.Put("build-1", "x", "1", "help", &models.Node{Name: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := c.SetLatest("request", "build-1"); err != nil {
		t.Fatal(err)
	}
	lookup("a hit", "build-1", "", time.Hour)
	lookup("another build", "build-2", cache.MissBinaryChanged, 0)

	db, err := sql.Open("sqlite", filepath.Join(dir, "cache.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE trees SET cached_at = 1`); err != nil {
		t.Fatal(err)
	}
	lookup("an old entry", "build-1", cache.MissExpired, time.Hour)

	if _, err := db.Exec(`UPDATE trees SET data = 'not json'`); err != nil {
		t.Fatal(err)
	}
	if node, _, err := c.Lookup("build-1", "request", 0); err == nil || node != nil {
		t.Errorf("a corrupt entry: node %v, err %v; want an error", node, err)
	}

	if _, err := c.ClearCLI("x"); err != nil {
		t.Fatal(err)
	}
	lookup("a cleared cache", "build-2", cache.MissNoEntry, 0)
}
