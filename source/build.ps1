param(
    [string]$Go = "go",
    [string]$BinDir = ""
)

$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
if ([string]::IsNullOrWhiteSpace($BinDir)) {
    $BinDir = Join-Path (Split-Path -Parent $root) "bin"
}
New-Item -ItemType Directory -Force -Path $BinDir | Out-Null

Write-Host "== Build engine =="
Push-Location (Join-Path $root "engine")
try {
    & $Go build -buildvcs=false -trimpath `
        -ldflags '-s -w -X google.golang.org/protobuf/reflect/protoregistry.conflictPolicy=ignore' `
        -o (Join-Path $BinDir "csgo2-engine.exe") .
    if ($LASTEXITCODE -ne 0) { throw "engine build failed" }
}
finally { Pop-Location }

Write-Host "== Build CLI =="
Push-Location (Join-Path $root "cli")
try {
    & $Go build -buildvcs=false -trimpath -ldflags '-s -w' -o (Join-Path $BinDir "csgo2cs2.exe") .
    if ($LASTEXITCODE -ne 0) { throw "CLI build failed" }
}
finally { Pop-Location }

Write-Host "== Build compact GUI =="
Push-Location (Join-Path $root "compactgui")
try {
    & $Go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' `
        -o (Join-Path $BinDir "csgo2cs2-gui.exe") .
    if ($LASTEXITCODE -ne 0) { throw "compact GUI build failed" }
}
finally { Pop-Location }

Write-Host "== Build optional native fallback =="
$csc = Join-Path $env:WINDIR "Microsoft.NET\Framework64\v4.0.30319\csc.exe"
$icon = Join-Path $BinDir "csgo2cs2.ico"
if ((Test-Path -LiteralPath $csc) -and (Test-Path -LiteralPath $icon)) {
    Push-Location (Join-Path $root "gui")
    try {
        & $csc /nologo /target:winexe /platform:x64 /optimize+ /codepage:65001 /utf8output `
            /win32manifest:app.manifest "/win32icon:$icon" `
            /r:System.dll /r:System.Drawing.dll /r:System.Windows.Forms.dll `
            "/out:$(Join-Path $BinDir 'csgo2cs2-gui-legacy.exe')" Program.cs
        if ($LASTEXITCODE -ne 0) { throw "legacy GUI build failed" }
    }
    finally { Pop-Location }
} else {
    Write-Host "Legacy GUI compiler not found; retain the supplied fallback executable."
}

Write-Host ""
Write-Host "Build OK -> $BinDir"
Write-Host "Note: build needs Go 1.24+ with module network access. If proxy.golang.org is"
Write-Host 'unreachable, set GOPROXY in the environment (for example https://goproxy.cn,direct) and retry.'
