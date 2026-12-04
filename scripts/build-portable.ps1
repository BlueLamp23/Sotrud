<#
.SYNOPSIS
    Собирает автономный бинарник: фронтенд и SQL-схема вшиваются внутрь.

.DESCRIPTION
    Шаги:
      1. npm install + npm run build  → frontend/dist
      2. копия dist  → backend/internal/web/assets/dist
      3. копия database/init.sql → backend/internal/web/assets/init.sql
      4. go build cmd/app → dist/Sotrud.exe
    После этого достаточно одного файла: двойной клик открывает сайт
    в браузере, база создаётся рядом автоматически.

.EXAMPLE
    powershell -ExecutionPolicy Bypass -File scripts/build-portable.ps1
#>

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$frontend = Join-Path $root 'frontend'
$backend = Join-Path $root 'backend'
$assets = Join-Path $backend 'internal\web\assets'
$outDir = Join-Path $root 'dist'

Write-Host '=== 1/4 Сборка фронтенда ===' -ForegroundColor Cyan
Push-Location $frontend
try {
    if (-not (Test-Path 'node_modules')) {
        Write-Host 'npm install...'
        npm install --no-audit --no-fund
    }
    npm run build
} finally {
    Pop-Location
}

Write-Host '=== 2/4 Копирование фронтенда в assets ===' -ForegroundColor Cyan
if (Test-Path (Join-Path $assets 'dist')) {
    Remove-Item (Join-Path $assets 'dist') -Recurse -Force
}
New-Item -ItemType Directory -Force -Path $assets | Out-Null
Copy-Item (Join-Path $frontend 'dist') (Join-Path $assets 'dist') -Recurse -Force

Write-Host '=== 3/4 Копирование SQL-схемы ===' -ForegroundColor Cyan
Copy-Item (Join-Path $root 'database\init.sql') (Join-Path $assets 'init.sql') -Force

Write-Host '=== 4/4 Сборка бинарника ===' -ForegroundColor Cyan
New-Item -ItemType Directory -Force -Path $outDir | Out-Null

$env:CGO_ENABLED = '0'
Push-Location $backend
try {
    go build -trimpath -ldflags '-s -w' -o (Join-Path $outDir 'Sotrud.exe') ./cmd/app
} finally {
    Pop-Location
}

$exe = Get-Item (Join-Path $outDir 'Sotrud.exe')
$sizeMb = [math]::Round($exe.Length / 1MB, 1)

Write-Host ''
Write-Host "Готово: $($exe.FullName) ($sizeMb МБ)" -ForegroundColor Green
Write-Host 'Этот файл можно переносить на любой компьютер:'
Write-Host '  - двойной клик → откроется браузер;'
Write-Host '  - рядом появится папка sotrud-data (база и выгрузки);'
Write-Host '  - ничего устанавливать не нужно.'
