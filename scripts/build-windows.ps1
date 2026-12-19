param([string]$Nsis = "${env:ProgramFiles(x86)}\NSIS\makensis.exe")
$ErrorActionPreference = 'Stop'
# Windows PowerShell 5.1 can default to older TLS versions on some systems.
if ($PSVersionTable.PSVersion.Major -lt 6) {
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
}
function Download-Dependency([string]$Uri, [string]$Destination) {
    $curl = Join-Path $env:SystemRoot 'System32\curl.exe'
    if (Test-Path -LiteralPath $curl) {
        & $curl --fail --location --silent --show-error --connect-timeout 20 --max-time 180 --output $Destination $Uri
        if ($LASTEXITCODE -eq 0) { return }
        Remove-Item -LiteralPath $Destination -Force -ErrorAction SilentlyContinue
        Write-Warning 'curl download failed; retrying with Invoke-WebRequest.'
    }
    try {
        Invoke-WebRequest -Uri $Uri -OutFile $Destination -TimeoutSec 180 -UseBasicParsing
    } catch {
        Remove-Item -LiteralPath $Destination -Force -ErrorAction SilentlyContinue
        throw
    }
}
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    if (!$env:GOSUMDB -or $env:GOSUMDB -eq 'off') { $env:GOSUMDB = 'sum.golang.org' }
    $stage = Join-Path $root 'dist/staging'
    $portable = Join-Path $root 'dist/portable'
    $dependencies = Join-Path $root 'dist/prerequisites'
    New-Item -ItemType Directory -Force $stage, $portable, $dependencies | Out-Null
    pnpm.cmd --dir frontend install --frozen-lockfile
    if ($LASTEXITCODE) { throw 'Frontend dependency installation failed.' }
    pnpm.cmd --dir frontend build
    if ($LASTEXITCODE) { throw 'Frontend build failed.' }
    go build -mod=readonly -trimpath -tags 'production,with_gvisor,with_wireguard,with_quic' -ldflags '-s -w -H windowsgui' -o "$stage/IranDirectManager.exe" .
    if ($LASTEXITCODE) { throw 'Desktop build failed.' }
    go build -mod=readonly -trimpath -tags 'with_gvisor,with_wireguard,with_quic' -ldflags '-s -w' -o "$stage/IranDirectManagerService.exe" ./cmd/service
    if ($LASTEXITCODE) { throw 'Service build failed.' }
    $wintun = Join-Path $dependencies 'wintun.zip'
    $wintunHash = '07C256185D6EE3652E09FA55C0B673E2624B565E02C4B9091C79CA7D2F24EF51'
    if (!(Test-Path -LiteralPath $wintun) -or (Get-FileHash -LiteralPath $wintun).Hash -ne $wintunHash) {
        Download-Dependency 'https://www.wintun.net/builds/wintun-0.14.1.zip' $wintun
    }
    if ((Get-FileHash -LiteralPath $wintun).Hash -ne $wintunHash) {
        throw 'Wintun package failed the version-pinned SHA-256 check.'
    }
    Expand-Archive -LiteralPath $wintun -DestinationPath $dependencies -Force
    Copy-Item -LiteralPath "$dependencies/wintun/bin/amd64/wintun.dll" -Destination $stage
    Copy-Item -LiteralPath "$dependencies/wintun/LICENSE.txt" -Destination "$stage/Wintun-LICENSE.txt"
    $bootstrap = Join-Path $dependencies 'MicrosoftEdgeWebview2Setup.exe'
    if (!(Test-Path -LiteralPath $bootstrap) -or (Get-Item -LiteralPath $bootstrap).Length -eq 0) {
        Download-Dependency 'https://go.microsoft.com/fwlink/p/?LinkId=2124703' $bootstrap
    }
    $signature = Get-AuthenticodeSignature -LiteralPath $bootstrap
    if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch 'CN=Microsoft Corporation') {
        throw 'WebView2 bootstrapper failed Microsoft publisher verification.'
    }
    & $Nsis (Join-Path $root 'installer\setup.nsi')
    if ($LASTEXITCODE) { throw 'Installer build failed.' }
    Copy-Item -LiteralPath "$stage/IranDirectManager.exe", "$stage/wintun.dll", "$stage/Wintun-LICENSE.txt", 'README.md', 'LICENSE', 'NOTICE.md' -Destination $portable
    Copy-Item -LiteralPath 'docs' -Destination $portable -Recurse -Force
    New-Item -ItemType File -Force "$portable/portable.flag" | Out-Null
    Compress-Archive -Path "$portable/*" -DestinationPath "$root/dist/IranDirectManager-Portable-x64.zip" -Force
    $artifacts = Get-Item "$root/dist/IranDirectManager-Setup-x64.exe", "$root/dist/IranDirectManager-Portable-x64.zip"
    $artifacts | Get-FileHash | ForEach-Object { "$($_.Hash.ToLowerInvariant())  $([IO.Path]::GetFileName($_.Path))" } | Set-Content -Encoding ascii "$root/dist/SHA256SUMS.txt"
} finally {
    Pop-Location
}
