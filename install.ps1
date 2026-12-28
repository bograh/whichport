# Install whichport on Windows.
#
#   irm https://raw.githubusercontent.com/bograh/whichport/main/install.ps1 | iex
#
# Environment overrides:
#   $env:WHICHPORT_VERSION  release tag to install, e.g. v0.2.0 (default: latest)
#   $env:INSTALL_DIR        where to put whichport.exe
#                           (default: $env:LOCALAPPDATA\Programs\whichport)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # makes Invoke-WebRequest much faster

    $repo = 'bograh/whichport'

    $arch = switch ($env:PROCESSOR_ARCHITECTURE) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        default { throw "Unsupported architecture: $env:PROCESSOR_ARCHITECTURE" }
    }

    $asset = "whichport_windows_$arch.zip"
    $version = if ($env:WHICHPORT_VERSION) { $env:WHICHPORT_VERSION } else { 'latest' }
    $base = if ($version -eq 'latest') {
        "https://github.com/$repo/releases/latest/download"
    } else {
        "https://github.com/$repo/releases/download/$version"
    }

    $dir = if ($env:INSTALL_DIR) { $env:INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\whichport' }
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("whichport-" + [guid]::NewGuid())
    New-Item -ItemType Directory -Force -Path $tmp | Out-Null

    try {
        Write-Host "==> Downloading $asset ($version)" -ForegroundColor Magenta
        $zip = Join-Path $tmp $asset
        Invoke-WebRequest -UseBasicParsing -Uri "$base/$asset" -OutFile $zip

        $sums = $null
        try {
            $sums = (Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt").Content
            if ($sums -is [byte[]]) { $sums = [Text.Encoding]::UTF8.GetString($sums) }
        } catch {
            Write-Warning "Could not fetch checksums.txt; skipping verification"
        }
        if ($sums) {
            $line = ($sums -split "`n") | Where-Object { $_ -match "\s$([regex]::Escape($asset))\s*$" } | Select-Object -First 1
            if ($line) {
                $expected = ($line -split '\s+')[0].ToLower()
                $actual = (Get-FileHash -Algorithm SHA256 $zip).Hash.ToLower()
                if ($expected -ne $actual) { throw "Checksum mismatch for $asset" }
                Write-Host "==> Checksum verified" -ForegroundColor Magenta
            }
        }

        Expand-Archive -Path $zip -DestinationPath $tmp -Force
        New-Item -ItemType Directory -Force -Path $dir | Out-Null
        Copy-Item -Force (Join-Path $tmp 'whichport.exe') (Join-Path $dir 'whichport.exe')
    } finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not (($userPath -split ';') -contains $dir)) {
        $newPath = if ([string]::IsNullOrEmpty($userPath)) { $dir } else { "$userPath;$dir" }
        [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
        $env:Path = "$env:Path;$dir"
        Write-Host "==> Added $dir to your user PATH (restart other terminals to pick it up)" -ForegroundColor Magenta
    }

    $installed = & (Join-Path $dir 'whichport.exe') -version
    Write-Host "==> Installed $installed to $dir" -ForegroundColor Green
    Write-Host ""
    Write-Host "Run 'whichport' to explore ports (run as Administrator to see every process)."
}
