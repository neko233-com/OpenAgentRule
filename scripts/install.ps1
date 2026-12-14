#Requires -Version 5.1
[CmdletBinding()]
param(
    [string]$Version = $(if ($env:OAR_VERSION) { $env:OAR_VERSION } else { 'latest' }),
    [string]$InstallDir = $(if ($env:OAR_INSTALL_DIR) { $env:OAR_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\oar' }),
    [string]$GithubPrefix = $(if ($env:OAR_GITHUB_PREFIX) { $env:OAR_GITHUB_PREFIX } else { '' }),
    [string]$ReleaseBaseUrl = $(if ($env:OAR_RELEASE_BASE_URL) { $env:OAR_RELEASE_BASE_URL } else { '' }),
    [string]$ArchiveFile = $(if ($env:OAR_ARCHIVE_FILE) { $env:OAR_ARCHIVE_FILE } else { '' }),
    [string]$ChecksumsFile = $(if ($env:OAR_CHECKSUMS_FILE) { $env:OAR_CHECKSUMS_FILE } else { '' }),
    [switch]$NoPathUpdate = ($env:OAR_NO_PATH_UPDATE -eq '1')
)

$ErrorActionPreference = 'Stop'
$repo = 'neko233-com/OpenAgentRule'
$target = 'windows_amd64'
if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64' -or $env:PROCESSOR_ARCHITEW6432 -eq 'ARM64') { $target = 'windows_arm64' }
$apiUrl = "https://api.github.com/repos/$repo/releases/latest"
$mirrors = @('https://ghfast.top/', 'https://ghproxy.net/', 'https://gh-proxy.com/')
if ($env:OAR_UPDATE_MIRRORS) {
    $mirrors = @($env:OAR_UPDATE_MIRRORS -split ',' | ForEach-Object { $_.Trim() } | Where-Object { $_ })
}

function Download-File([string]$Url, [string]$Destination, [int]$TimeoutSec = 180) {
    Write-Host "Downloading $Url"
    Invoke-WebRequest -Uri $Url -OutFile $Destination -UseBasicParsing -TimeoutSec $TimeoutSec -Headers @{ 'User-Agent' = 'oar-installer' }
}

function Resolve-LatestVersion {
    if ($ReleaseBaseUrl) {
        $candidate = $ReleaseBaseUrl.TrimEnd('/').Split('/')[-1]
        if ($candidate -match '^v\d+\.\d+\.\d+') { return $candidate }
    }
    $routes = @($apiUrl)
    if (-not $GithubPrefix) {
        $routes += @($mirrors | ForEach-Object { "$_$apiUrl" })
    } else {
        $routes = @("$($GithubPrefix.TrimEnd('/'))/$apiUrl")
    }
    foreach ($route in $routes) {
        try {
            $metadata = Join-Path $temp 'latest.json'
            Download-File $route $metadata 30
            $release = Get-Content -LiteralPath $metadata -Raw | ConvertFrom-Json
            if ($release.tag_name -match '^v\d+\.\d+\.\d+') { return [string]$release.tag_name }
        } catch {
            Write-Host "Metadata route failed: $route"
        }
    }
    throw "Could not resolve the latest release. Set -Version vX.Y.Z or OAR_VERSION."
}

$temp = Join-Path ([System.IO.Path]::GetTempPath()) ("oar-install-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $temp -Force | Out-Null
try {
    if ($Version -eq 'latest') { $Version = Resolve-LatestVersion }
    if ($Version -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$') {
        throw "Invalid version '$Version'. Expected latest or a release such as v0.4.0."
    }
    $asset = "oar_${Version}_${target}.zip"
    $directBase = "https://github.com/$repo/releases/download/$Version"
    $bases = @()
    if ($ReleaseBaseUrl) {
        $base = $ReleaseBaseUrl.TrimEnd('/')
        if ($base -notmatch '^https?://') { throw 'OAR_RELEASE_BASE_URL must be an http(s) URL.' }
        $bases = @($base)
    } elseif ($GithubPrefix) {
        $prefix = $GithubPrefix.TrimEnd('/')
        if ($prefix -notmatch '^https?://') { throw 'OAR_GITHUB_PREFIX must be an http(s) URL prefix.' }
        $bases = @("$prefix/$directBase")
    } else {
        $bases = @($directBase) + @($mirrors | ForEach-Object { "$($_.TrimEnd('/'))/$directBase" })
    }

    $archive = Join-Path $temp $asset
    $checksums = Join-Path $temp 'checksums.txt'
    if ($ArchiveFile) {
        if (-not (Test-Path -LiteralPath $ArchiveFile -PathType Leaf)) { throw "Archive not found: $ArchiveFile" }
        Copy-Item -LiteralPath $ArchiveFile -Destination $archive
    } else {
        $downloaded = $false
        foreach ($base in $bases) {
            try { Download-File "$base/$asset" $archive; $downloaded = $true; break } catch { Write-Host "Archive route failed: $base" }
        }
        if (-not $downloaded) { throw "Could not download $asset from any configured route." }
    }
    if ($ChecksumsFile) {
        if (-not (Test-Path -LiteralPath $ChecksumsFile -PathType Leaf)) { throw "Checksums file not found: $ChecksumsFile" }
        Copy-Item -LiteralPath $ChecksumsFile -Destination $checksums
    } else {
        $downloaded = $false
        foreach ($base in $bases) {
            try { Download-File "$base/checksums.txt" $checksums; $downloaded = $true; break } catch { Write-Host "Checksum route failed: $base" }
        }
        if (-not $downloaded) { throw "Could not download checksums.txt from any configured route." }
    }
    $expectedLine = Get-Content -LiteralPath $checksums | Where-Object {
        $parts = $_.Trim() -split '\s+', 2
        $parts.Count -eq 2 -and $parts[1].Trim().TrimStart('*') -eq $asset
    } | Select-Object -First 1
    if (-not $expectedLine) { throw "No SHA-256 entry for $asset in checksums.txt." }
    $expected = (($expectedLine.Trim() -split '\s+')[0]).ToLowerInvariant()
    $actual = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($expected -notmatch '^[0-9a-f]{64}$' -or $actual -ne $expected) {
        throw "SHA-256 verification failed for $asset. Expected $expected, got $actual. Do not run the installer again until the download source is trusted."
    }
    Write-Host "SHA-256 verified: $actual"

    Expand-Archive -LiteralPath $archive -DestinationPath (Join-Path $temp 'unpacked') -Force
    $binary = Get-ChildItem -LiteralPath (Join-Path $temp 'unpacked') -Recurse -Filter 'oar.exe' | Select-Object -First 1
    if (-not $binary) { throw 'Release archive does not contain oar.exe.' }
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $destination = Join-Path $InstallDir 'oar.exe'
    Copy-Item -LiteralPath $binary.FullName -Destination $destination -Force
    & $destination --version
    Write-Host "Installed oar to $destination"

    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    $pathEntries = if ($userPath) { $userPath -split ';' } else { @() }
    $alreadyOnPath = $pathEntries | Where-Object { $_.TrimEnd('\') -eq $InstallDir.TrimEnd('\') }
    if (-not $alreadyOnPath -and -not $NoPathUpdate) {
        $newPath = if ([string]::IsNullOrWhiteSpace($userPath)) { $InstallDir } else { "$userPath;$InstallDir" }
        [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "Added $InstallDir to the user PATH. Open a new terminal if oar is not found yet."
    } elseif (-not $alreadyOnPath) {
        Write-Host "Add this directory to your user PATH: $InstallDir"
    }
} catch {
    Write-Error $_
    Write-Host 'Alternatives:'
    Write-Host '  1. Retry with the official URL by unsetting OAR_GITHUB_PREFIX.'
    Write-Host '  2. Use Go proxy: $env:GOPROXY = "https://goproxy.cn,direct"; go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest'
    Write-Host '  3. Download and verify the release archive on another machine, then use -ArchiveFile and -ChecksumsFile with local trusted files.'
    exit 1
} finally {
    Remove-Item -LiteralPath $temp -Recurse -Force -ErrorAction SilentlyContinue
}
