---
title: "update"
description: "treemand update: replace treemand with the latest release, verified like install.sh, or just check for one."
weight: 12
---

# treemand update

Check for the latest release and, when it is newer, replace this treemand with it in place.

## Usage

```bash
# only report the installed and latest versions
treemand update --check
# current  {{< release 1 >}}
# latest   {{< release >}}
# a newer release is available; run treemand update to install it

treemand update
# current  {{< release 1 >}}
# latest   {{< release >}}
# downloading treemand_linux_amd64.tar.gz ({{< release >}})
# signature OK (signed by aallbrig/treemand release workflow, {{< release >}})
# checksum OK (…)
# updated /home/you/.local/bin/treemand to {{< release >}}
```

The release is checked exactly as [install.sh](../../installation/) checks it: the archive must match its
SHA-256 in `checksums.txt`, and when [cosign](https://docs.sigstore.dev/cosign/system_config/installation/)
is on your `PATH`, `checksums.txt` must carry a Sigstore signature from treemand's release workflow at
that tag. Nothing changes unless every check passes, and the new binary replaces the old one in a
single rename, so a failed or interrupted update leaves the old treemand working. The man page `install.sh`
installed (`~/.local/share/man/man1/treemand.1`, or `/usr/local/share/man/man1` for `--system`) is
refreshed too.

## Package-managed installs

A treemand installed by Homebrew, or by a system package in `/usr/bin`, belongs to that package
manager. `treemand update` leaves it alone and prints the command to use instead, such as
`brew upgrade treemand`.

## When it cannot update

- **The directory is not writable**: update stops before downloading and names the directory. Run it
  as a user who can write there, or reinstall with `install.sh --dir`.
- **A development build** (`treemand version` says `dev`, or a pre-release or Go pseudo-version from
  `go install` at a commit) is not a release, so update refuses rather than overwrite it; install a
  release with the one-line installer.
- **Windows** is not supported yet: run the [PowerShell installer](../../installation/#windows-install-script-powershell)
  again instead. `treemand update` prints the exact command for the folder this treemand is in.

`TREEMAND_BASE_URL` points update at another release mirror, as it does for `install.sh`.
