# treemand installer for Windows (Windows PowerShell 5.1 or PowerShell 7): downloads
# the release archive from https://treemand.dev/releases/, verifies the release's
# signature (when cosign is installed) and the archive's SHA-256 checksum, installs
# treemand.exe for the current user and puts its directory on the user's PATH. It
# never needs administrator rights.
#
#   irm https://treemand.dev/install.ps1 | iex
#   & ([scriptblock]::Create((irm https://treemand.dev/install.ps1))) --version v0.31.0
#
# Trust: checksums.txt is signed keyless by the release workflow (Sigstore). With
# cosign on PATH, the signature must match aallbrig/treemand's release.yml at the
# requested tag, so a tampered mirror or archive is refused. Without cosign only
# the checksum is checked, which catches corruption but not a compromised release
# (pass --require-signature to refuse that case).
#
# Notes for editing: `irm | iex` runs this text in the caller's own session, so
# everything lives in one child scope and failures `throw` (`exit` would close the
# user's window). Keep it ASCII, and avoid Get-FileHash and Expand-Archive: in
# Windows PowerShell they are script modules, which the default execution policy
# (Restricted) refuses to load.
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # the progress bar slows downloads down a lot
  Set-StrictMode -Version 2

  $signerRepo = 'aallbrig/treemand'
  $cosignDocs = 'https://docs.sigstore.dev/cosign/system_config/installation/'

  function Get-Setting([string] $Name, [string] $Default) {
    $value = [Environment]::GetEnvironmentVariable($Name)
    if ($value) { $value } else { $Default }
  }
  function Write-Note([string] $Text) { Write-Host "install.ps1: $Text" -ForegroundColor Yellow }

  $baseUrl = (Get-Setting 'TREEMAND_BASE_URL' 'https://treemand.dev/releases').TrimEnd('/')
  $cosign = Get-Setting 'TREEMAND_COSIGN' 'cosign'
  # The registry key (under HKEY_CURRENT_USER) that holds the user's PATH; tests use another.
  $envKey = Get-Setting 'TREEMAND_ENV_KEY' 'Environment'
  $version = Get-Setting 'TREEMAND_VERSION' 'latest'
  $dir = Get-Setting 'TREEMAND_INSTALL_DIR' ''
  $requireSignature = (Get-Setting 'TREEMAND_REQUIRE_SIGNATURE' '0') -eq '1'
  $verifySignature = $true
  $editPath = $true
  $dryRun = $false
  $uninstall = $false

  $usage = @'
Usage: install.ps1 [options]

Installs treemand from https://treemand.dev/releases/ for the current user,
verifying the release signature (when cosign is installed) and the SHA-256
checksum, and adds its directory to your PATH. No administrator rights needed.

Options:
  --version VERSION      install this release (for example v0.31.0); default: latest
  --dir DIR              install into DIR (default: %LOCALAPPDATA%\Programs\treemand)
  --no-path              do not add the directory to your PATH
  --require-signature    refuse to install unless cosign verifies the release signature
  --no-verify-signature  skip the signature check (releases before v0.6.2 are unsigned)
  --dry-run              show what would be downloaded and installed, then stop
  --uninstall            remove treemand.exe; when that leaves its directory empty,
                         remove the directory and its PATH entry too
  -h, --help             show this help

Pass options to the one-line install like this:
  & ([scriptblock]::Create((irm https://treemand.dev/install.ps1))) --version v0.31.0

PowerShell spelling works too: -Version v0.31.0, -DryRun, -Uninstall.

Environment: TREEMAND_VERSION, TREEMAND_INSTALL_DIR, TREEMAND_ARCH (overrides
detection), TREEMAND_REQUIRE_SIGNATURE=1, TREEMAND_BASE_URL (another location with
the same <version>/<file> layout, for example
https://github.com/aallbrig/treemand/releases/download for older releases).
'@

  # --no-path, -no-path and -NoPath are the same option.
  for ($i = 0; $i -lt $args.Count; $i++) {
    $option = [string] $args[$i]
    $name = if ($option.StartsWith('-')) { $option.Replace('-', '').ToLowerInvariant() } else { '' }
    if ($name -eq 'version' -or $name -eq 'dir') {
      $i++
      if ($i -ge $args.Count -or -not $args[$i]) { throw "$option needs a value" }
      if ($name -eq 'version') { $version = [string] $args[$i] } else { $dir = [string] $args[$i] }
      continue
    }
    switch ($name) {
      'nopath' { $editPath = $false }
      'requiresignature' { $requireSignature = $true }
      'noverifysignature' { $verifySignature = $false }
      'dryrun' { $dryRun = $true }
      'uninstall' { $uninstall = $true }
      { $_ -eq 'h' -or $_ -eq 'help' } { Write-Host $usage; return }
      default { throw "unknown option: $option (try --help)" }
    }
  }

  if ($requireSignature -and -not $verifySignature) {
    throw '--require-signature and --no-verify-signature contradict each other'
  }
  if ([Environment]::OSVersion.Platform -ne 'Win32NT') {
    throw 'install.ps1 is for Windows; on Linux and macOS use: curl -fsSL https://treemand.dev/install.sh | sh'
  }
  if ($version -ne 'latest' -and -not $version.StartsWith('v')) { $version = "v$version" }

  if (-not $dir) {
    if (-not $env:LOCALAPPDATA) { throw 'LOCALAPPDATA is not set; pass --dir' }
    $dir = Join-Path $env:LOCALAPPDATA 'Programs\treemand'
  }
  # An absolute path: PATH needs one, and .NET resolves relative paths elsewhere.
  $dir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($dir)
  if ($dir.Length -gt 3) { $dir = $dir.TrimEnd('\') }
  $exe = Join-Path $dir 'treemand.exe'

  # PATH helpers. The user's PATH is read and written unexpanded, straight from the
  # registry: [Environment]::SetEnvironmentVariable would freeze entries such as
  # %USERPROFILE%\bin at their current value.
  function Test-SameDir([string] $Entry, [string] $Directory) {
    $expanded = [Environment]::ExpandEnvironmentVariables($Entry.Trim().Trim('"'))
    $expanded.TrimEnd('\') -eq $Directory.TrimEnd('\')
  }
  function Test-OnPath([string] $PathValue, [string] $Directory) {
    @($PathValue -split ';' | Where-Object { $_ -and (Test-SameDir $_ $Directory) }).Count -gt 0
  }
  function Get-UserPath {
    $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey($envKey)
    if (-not $key) { return '' }
    try { [string] $key.GetValue('Path', '', 'DoNotExpandEnvironmentNames') } finally { $key.Close() }
  }
  function Set-UserPath([string] $Value) {
    $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($envKey)
    try { $key.SetValue('Path', $Value, 'ExpandString') } finally { $key.Close() }
    # Setting and removing a throwaway variable tells running programs (Explorer) to
    # reload the environment, so new terminals see the change without signing out.
    $throwaway = 'treemand-install-' + [Guid]::NewGuid().ToString('N')
    [Environment]::SetEnvironmentVariable($throwaway, '1', 'User')
    [Environment]::SetEnvironmentVariable($throwaway, [NullString]::Value, 'User')
  }
  # Drop only our entry, keeping the others exactly as they are.
  function Remove-PathEntry([string] $PathValue, [string] $Directory) {
    @($PathValue -split ';' | Where-Object { -not ($_ -and (Test-SameDir $_ $Directory)) }) -join ';'
  }

  # Files an install moved aside or did not finish. Matched exactly: Windows wildcards
  # such as .treemand.* also match the .treemand config directory.
  function Get-Leftover {
    if (-not (Test-Path -LiteralPath $dir)) { return }
    Get-ChildItem -LiteralPath $dir -Force |
      Where-Object { -not $_.PSIsContainer -and $_.Name -match '^\.treemand\.[0-9a-f]{32}\.(new|old)$' }
  }
  function Test-NothingIn([string] $Directory) {
    -not (Test-Path -LiteralPath $Directory) -or @(Get-ChildItem -LiteralPath $Directory -Force).Count -eq 0
  }

  if ($uninstall) {
    if ($dryRun) { Write-Host "would remove    $exe"; return }
    $found = Test-Path -LiteralPath $exe
    $userPath = Get-UserPath
    $onPath = Test-OnPath $userPath $dir
    # Leftovers or a stale PATH entry alone are worth finishing an earlier uninstall for.
    if (-not $found -and -not (Get-Leftover) -and -not ($onPath -and (Test-NothingIn $dir))) {
      throw "treemand is not installed in $dir (pass --dir if it is elsewhere)"
    }
    if ($found) {
      try { Remove-Item -LiteralPath $exe -Force }
      catch { throw "could not remove $exe (is treemand still running?): $($_.Exception.Message)" }
      Write-Host "removed $exe"
    }
    Get-Leftover | Remove-Item -Force -ErrorAction SilentlyContinue
    if (Get-Leftover) {
      Write-Note "an older treemand is still running from $dir; close it and run --uninstall again to finish"
      return
    }
    if (Test-NothingIn $dir) {
      if ($onPath) {
        Set-UserPath (Remove-PathEntry $userPath $dir)
        Write-Host "removed $dir from your PATH"
      }
      $env:Path = Remove-PathEntry $env:Path $dir
      if (Test-Path -LiteralPath $dir) {
        try { Remove-Item -LiteralPath $dir -Force }
        catch { Write-Note "could not remove the empty folder $dir (is a terminal open in it?)" }
      }
    }
    return
  }

  # A 32-bit PowerShell on 64-bit Windows reports x86; ARCHITEW6432 has the real CPU.
  $arch = Get-Setting 'TREEMAND_ARCH' (Get-Setting 'PROCESSOR_ARCHITEW6432' "$env:PROCESSOR_ARCHITECTURE")
  $arch = $arch.ToLowerInvariant()
  if ($arch -eq 'arm64' -or $arch -eq 'aarch64') {
    Write-Note 'there is no arm64 build for Windows yet; installing the amd64 build, which Windows 11 runs through emulation'
  } elseif ($arch -ne 'amd64' -and $arch -ne 'x86_64') {
    throw "unsupported CPU architecture: $arch (the Windows build is for amd64)"
  }
  $asset = 'treemand_windows_amd64.zip'
  $cosignFound = [bool] (Get-Command $cosign -CommandType Application -ErrorAction SilentlyContinue)

  if ($dryRun) {
    Write-Host "would download  $baseUrl/$version/$asset (latest resolves via $baseUrl/latest.txt)"
    if (-not $verifySignature) { Write-Host 'would skip      signature check (--no-verify-signature)' }
    elseif ($cosignFound) { Write-Host 'would verify    checksums.txt signature with cosign' }
    else { Write-Host 'would skip      signature check (cosign not found)' }
    Write-Host 'would verify    against checksums.txt (SHA-256)'
    Write-Host "would install   treemand.exe into $dir"
    if ($editPath) { Write-Host "would add       $dir to your PATH, unless it is there" }
    return
  }

  if ($PSVersionTable.PSVersion.Major -lt 6) {
    # Older Windows builds leave TLS 1.2 off by default.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
  }
  function Save-Url([string] $Url, [string] $Destination, [string] $Hint) {
    try { Invoke-WebRequest -Uri $Url -OutFile $Destination -UseBasicParsing }
    catch { throw "could not download $Url$Hint ($($_.Exception.Message))" }
  }

  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('treemand-install-' + [Guid]::NewGuid().ToString('N'))
  New-Item -ItemType Directory -Path $tmp | Out-Null
  try {
    # Resolve "latest" to a tag first, so the signature check can pin that exact tag.
    if ($version -eq 'latest') {
      Save-Url "$baseUrl/latest.txt" "$tmp\latest.txt"
      $version = [IO.File]::ReadAllText("$tmp\latest.txt").Trim()
      if ($version -notmatch '^v[0-9][0-9A-Za-z.+-]*$') { throw "$baseUrl/latest.txt does not name a release" }
    }
    $releaseUrl = "$baseUrl/$version"

    Write-Host "downloading $asset ($version)"
    Save-Url "$releaseUrl/$asset" "$tmp\$asset"
    Save-Url "$releaseUrl/checksums.txt" "$tmp\checksums.txt"

    # Signature first: only a checksums.txt signed by this repo's release workflow
    # at this tag is trusted to vouch for the archive.
    if (-not $verifySignature) {
      Write-Note 'signature check skipped (--no-verify-signature); the checksum is still verified'
    } elseif ($cosignFound) {
      Save-Url "$releaseUrl/checksums.txt.sigstore.json" "$tmp\checksums.txt.sigstore.json" `
        '; refusing to install without a signature (releases before v0.6.2 are unsigned: pass --no-verify-signature)'
      $cosignArgs = @(
        'verify-blob',
        '--bundle', "$tmp\checksums.txt.sigstore.json",
        '--certificate-identity', "https://github.com/$signerRepo/.github/workflows/release.yml@refs/tags/$version",
        '--certificate-oidc-issuer', 'https://token.actions.githubusercontent.com',
        "$tmp\checksums.txt")
      # cosign reports on stderr, which Windows PowerShell turns into errors.
      $ErrorActionPreference = 'Continue'
      $report = & $cosign @cosignArgs 2>&1 | Out-String
      $cosignExit = $LASTEXITCODE
      $ErrorActionPreference = 'Stop'
      if ($cosignExit -ne 0) {
        Write-Host $report
        throw "signature check failed for $version checksums.txt (needs cosign v2.4.2 or newer); nothing was installed"
      }
      Write-Host "signature OK (signed by $signerRepo release workflow, $version)"
    } elseif ($requireSignature) {
      throw "cosign is required by --require-signature but is not installed ($cosignDocs)"
    } else {
      Write-Note "cosign not found; skipped the signature check (the checksum is still verified). Install cosign to verify releases: $cosignDocs"
    }

    $want = ''
    foreach ($line in [IO.File]::ReadAllLines("$tmp\checksums.txt")) {
      $fields = @($line.Trim() -split '\s+')
      if ($fields.Count -eq 2 -and $fields[1] -ceq $asset) { $want = $fields[0] }
    }
    if (-not $want) { throw "checksums.txt has no entry for $asset; nothing was installed" }
    $sha256 = [Security.Cryptography.SHA256]::Create()
    $have = [BitConverter]::ToString($sha256.ComputeHash([IO.File]::ReadAllBytes("$tmp\$asset"))).Replace('-', '').ToLowerInvariant()
    if ($want -ne $have) {
      throw "checksum mismatch for $asset (expected $want, got $have); nothing was installed"
    }
    Write-Host "checksum OK ($have)"

    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::ExtractToDirectory("$tmp\$asset", "$tmp\unpacked")
    $new = "$tmp\unpacked\treemand_windows_amd64.exe"
    if (-not (Test-Path -LiteralPath $new)) { throw "$asset does not contain treemand_windows_amd64.exe" }

    # Copy under a temporary name, then rename, so a half-written file never has the
    # real name. Windows cannot overwrite a running program but can rename it, so the
    # old one moves aside first; the next install removes it if it is still in use.
    $stamp = [Guid]::NewGuid().ToString('N')
    $staged = Join-Path $dir ".treemand.$stamp.new"
    $old = Join-Path $dir ".treemand.$stamp.old"
    try {
      New-Item -ItemType Directory -Path $dir -Force | Out-Null
      Get-Leftover | Remove-Item -Force -ErrorAction SilentlyContinue
      Copy-Item -LiteralPath $new -Destination $staged
      if (Test-Path -LiteralPath $exe) { Move-Item -LiteralPath $exe -Destination $old }
      try { Move-Item -LiteralPath $staged -Destination $exe }
      catch {
        if (Test-Path -LiteralPath $old) { Move-Item -LiteralPath $old -Destination $exe }
        throw
      }
    } catch {
      Remove-Item -LiteralPath $staged -Force -ErrorAction SilentlyContinue
      throw "could not install into $dir (try --dir): $($_.Exception.Message)"
    }
    Remove-Item -LiteralPath $old -Force -ErrorAction SilentlyContinue
    Write-Host "installed $exe"
  } finally {
    Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
  }

  if (-not $editPath) {
    if (-not (Test-OnPath $env:Path $dir)) { Write-Note "$dir is not on your PATH (--no-path)" }
  } else {
    # Judge by the saved PATHs: this session's own may differ from what new terminals get.
    $userPath = Get-UserPath
    $machinePath = [string] [Environment]::GetEnvironmentVariable('Path', 'Machine')
    if (-not (Test-OnPath $userPath $dir) -and -not (Test-OnPath $machinePath $dir)) {
      Set-UserPath ((@($userPath.TrimEnd(';'), $dir) | Where-Object { $_ }) -join ';')
      Write-Host "added $dir to your PATH (terminals that are already open need a restart)"
    }
    # This session too, so treemand runs right away.
    if (-not (Test-OnPath $env:Path $dir)) { $env:Path = $env:Path.TrimEnd(';') + ";$dir" }
  }
  & $exe version
  $first = @(Get-Command treemand -CommandType Application -ErrorAction SilentlyContinue)
  if ($first.Count -gt 0 -and -not (Test-SameDir (Split-Path -Parent $first[0].Path) $dir)) {
    Write-Note "another treemand comes first on your PATH: $($first[0].Path). Delete it, or install over it with --dir"
  }
} @args
