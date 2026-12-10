param(
    [string]$OutDir = "dist",
    [string]$Version = "",
    [string]$PfxPath = "",
    [string]$PfxPassword = "",
    [string]$CertThumbprint = "",
    [string]$TimestampUrl = "http://timestamp.digicert.com",
    [switch]$SkipTests
)

$ErrorActionPreference = "Stop"
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
Push-Location $RepoRoot

try {
    if (-not $Version) {
        $mainText = Get-Content -Raw -Path (Join-Path $RepoRoot "cmd\handraw-mark\main.go")
        if ($mainText -match 'var\s+Version\s*=\s*"([^"]+)"') {
            $Version = $Matches[1]
        } else {
            throw "Could not determine Version from cmd\handraw-mark\main.go"
        }
    }

    Write-Host "==> Regenerating Windows PE resources (.syso) for v$Version"
    go run github.com/tc-hib/go-winres@v0.3.3 make --in "packaging\windows\winres.json" --out "cmd\handraw-mark\rsrc" --arch amd64
    if ($LASTEXITCODE -ne 0) { throw "go-winres failed with exit code $LASTEXITCODE" }

    if (-not $SkipTests) {
        Write-Host "==> Running go test ./..."
        go test ./...
        if ($LASTEXITCODE -ne 0) { throw "go test failed with exit code $LASTEXITCODE" }
    }

    New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
    $ExeOut = Join-Path $OutDir "handraw-mark.exe"

    # Build with -H windowsgui so launching the desktop app never flashes a console window,
    # WITHOUT -s -w so standard Go symbols remain intact (reduces AV false positives),
    # and WITH -trimpath so no local developer machine paths are embedded in the binary.
    Write-Host "==> Building $ExeOut (-H windowsgui -trimpath, full symbols)"
    go build -trimpath -ldflags "-H windowsgui -X main.Version=$Version" -o $ExeOut ./cmd/handraw-mark
    if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }

    if ($CertThumbprint -or $PfxPath) {
        $signtool = Get-Command signtool.exe -ErrorAction SilentlyContinue
        if (-not $signtool) {
            throw "signtool.exe not found in PATH; install Windows SDK to sign binary."
        }
        Write-Host "==> Authenticode signing $ExeOut"
        if ($PfxPath) {
            $args = @("sign", "/fd", "SHA256", "/tr", $TimestampUrl, "/td", "SHA256", "/f", $PfxPath)
            if ($PfxPassword) { $args += @("/p", $PfxPassword) }
            $args += $ExeOut
            & $signtool.Source @args
        } else {
            & $signtool.Source sign /fd SHA256 /tr $TimestampUrl /td SHA256 /sha1 $CertThumbprint $ExeOut
        }
        if ($LASTEXITCODE -ne 0) { throw "signtool failed with exit code $LASTEXITCODE" }
    }

    $hash = (Get-FileHash -Algorithm SHA256 $ExeOut).Hash.ToLower()
    $sumFile = Join-Path $OutDir "SHA256SUMS.txt"
    "$hash  handraw-mark.exe" | Out-File -FilePath $sumFile -Encoding ascii -NoNewline

    $RootExe = Join-Path $RepoRoot "handraw-mark.exe"
    if ((Resolve-Path $ExeOut).Path -ne $RootExe) {
        Get-ChildItem -Path $RepoRoot -Filter "handraw-mark.prev*.exe" -ErrorAction SilentlyContinue | ForEach-Object {
            Remove-Item -LiteralPath $_.FullName -Force -ErrorAction SilentlyContinue
        }
        Remove-Item -LiteralPath (Join-Path $RepoRoot "handraw-mark.exe~") -Force -ErrorAction SilentlyContinue
        try {
            Copy-Item -Force $ExeOut $RootExe -ErrorAction Stop
        } catch {
            if (Test-Path $RootExe) {
                $backupExe = Join-Path $RepoRoot ("handraw-mark.prev.{0}.exe" -f [DateTimeOffset]::UtcNow.ToUnixTimeSeconds())
                Write-Host "==> Root handraw-mark.exe is in use; renaming old binary to $(Split-Path -Leaf $backupExe)"
                Rename-Item -LiteralPath $RootExe -NewName (Split-Path -Leaf $backupExe) -ErrorAction Stop
            }
            Copy-Item -Force $ExeOut $RootExe -ErrorAction Stop
        }
        Write-Host "==> Updated root binary: $RootExe"
    }

    $vi = (Get-Item $ExeOut).VersionInfo
    Write-Host "==> Verified PE VersionInfo:"
    Write-Host ("    FileDescription : {0}" -f $vi.FileDescription)
    Write-Host ("    ProductName     : {0}" -f $vi.ProductName)
    Write-Host ("    CompanyName     : {0}" -f $vi.CompanyName)
    Write-Host ("    FileVersion     : {0} ({1})" -f $vi.FileVersion, $vi.FileVersionRaw)
    Write-Host ("    LegalCopyright  : {0}" -f $vi.LegalCopyright)
    Write-Host ("    SHA-256         : {0}" -f $hash)
}
finally {
    Pop-Location
}
