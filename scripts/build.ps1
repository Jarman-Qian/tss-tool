# ============================================================================
# TSS Tool Build Script
# 编译 Go 项目到 dist/tss-tool.exe
# ============================================================================

$ErrorActionPreference = "Stop"

$projectRoot = Split-Path -Parent $PSScriptRoot
$distDir = Join-Path $projectRoot "dist"
$outputPath = Join-Path $distDir "tss-tool.exe"

Write-Host "==> TSS Tool Build" -ForegroundColor Cyan
Write-Host "    Source : $projectRoot" -ForegroundColor Gray
Write-Host "    Output : $outputPath" -ForegroundColor Gray

# 创建 dist 目录
if (-not (Test-Path $distDir)) {
    New-Item -ItemType Directory -Path $distDir | Out-Null
    Write-Host "    Created: $distDir" -ForegroundColor Gray
}

# 编译
Push-Location $projectRoot
try {
    $env:CGO_ENABLED = "0"
    go build -ldflags "-s -w" -o $outputPath ./cmd/tss-tool

    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }
} finally {
    Pop-Location
}

$fileInfo = Get-Item $outputPath
$sizeKB = [math]::Round($fileInfo.Length / 1KB, 2)

Write-Host ""
Write-Host "    Done! $outputPath ($sizeKB KB)" -ForegroundColor Green
