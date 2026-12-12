# Antigravity 2.0 — Windows PowerShell Installer
# Author: KRISCO (Culture Of AI)
# Usage: irm https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.ps1 | iex

$ErrorActionPreference = "Stop"

$Repo = if ($env:ANTIGRAVITY_PROXY_REPO) { $env:ANTIGRAVITY_PROXY_REPO } else { "kriscokitchen/antigravity2.0" }
$Version = if ($env:ANTIGRAVITY_PROXY_VERSION) { $env:ANTIGRAVITY_PROXY_VERSION } else { "latest" }

$Arch = if ([Environment]::Is64BitOperatingSystem) {
    if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
} else {
    throw "Поддерживаются только 64-битные версии Windows."
}

$InstallDir = Join-Path $env:LOCALAPPDATA "antigravity-proxy"
$CliExe = Join-Path $InstallDir "antigravity-proxy.exe"
$GuiExe = Join-Path $InstallDir "antigravity-proxy-gui.exe"

$CliAsset = "antigravity-proxy-windows-$Arch.exe"
$GuiAsset = "antigravity-proxy-gui-windows-$Arch.exe"

if ($Version -eq "latest") {
    $BaseUrl = "https://github.com/$Repo/releases/latest/download"
} else {
    $BaseUrl = "https://github.com/$Repo/releases/download/$Version"
}

Write-Host "=== Antigravity 2.0 — Установка (Windows/$Arch) ===" -ForegroundColor Cyan
Write-Host ""

# 1. Check that official Antigravity.exe is installed
$AntigravityCandidates = @(
    (Join-Path $env:LOCALAPPDATA "Programs\Antigravity\Antigravity.exe"),
    (Join-Path $env:LOCALAPPDATA "Programs\Antigravity IDE\Antigravity IDE.exe"),
    (Join-Path $env:LOCALAPPDATA "Antigravity\Antigravity.exe"),
    (Join-Path $env:ProgramFiles "Antigravity\Antigravity.exe")
)
$AntigravityExe = $AntigravityCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $AntigravityExe) {
    Write-Warning "Официальный Antigravity.exe не найден в стандартных папках. Убедитесь, что он установлен."
}

# 2. Download CLI + GUI binaries (GUI has zero console window flash)
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

Write-Host "Скачиваю $CliAsset ..."
Invoke-WebRequest -Uri "$BaseUrl/$CliAsset" -OutFile $CliExe -UseBasicParsing

Write-Host "Скачиваю $GuiAsset ..."
Invoke-WebRequest -Uri "$BaseUrl/$GuiAsset" -OutFile $GuiExe -UseBasicParsing

# 3. Add InstallDir to User PATH
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not $UserPath) { $UserPath = "" }
$PathEntries = $UserPath.Split(";") | Where-Object { $_ -ne "" }
if ($PathEntries -notcontains $InstallDir) {
    $NewPath = ($PathEntries + $InstallDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
    $env:Path = "$env:Path;$InstallDir"
}

# 4. Create Desktop and Start Menu shortcuts ("Antigravity 2.0.lnk")
$WshShell = New-Object -ComObject WScript.Shell
$DesktopShortcut = Join-Path ([Environment]::GetFolderPath("Desktop")) "Antigravity 2.0.lnk"
$StartMenuShortcut = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Antigravity 2.0.lnk"

foreach ($ShortcutPath in @($DesktopShortcut, $StartMenuShortcut)) {
    $Shortcut = $WshShell.CreateShortcut($ShortcutPath)
    $Shortcut.TargetPath = $GuiExe
    $Shortcut.Arguments = "launch --gui"
    $Shortcut.WorkingDirectory = $InstallDir
    $Shortcut.Description = "Antigravity 2.0 (Proxy Launcher)"
    if ($AntigravityExe) {
        $Shortcut.IconLocation = "$AntigravityExe,0"
    }
    $Shortcut.Save()
}

Write-Host "Созданы ярлыки: Рабочий стол и Меню Пуск (Antigravity 2.0)" -ForegroundColor Green
Write-Host ""

# 5. Interactive proxy configuration
& $CliExe config

Write-Host ""
Write-Host "Готово! Запускайте «Antigravity 2.0» с Рабочего стола или из Меню Пуск." -ForegroundColor Green
Write-Host "Полезные команды (в PowerShell):"
Write-Host "  antigravity-proxy config     — изменить прокси"
Write-Host "  antigravity-proxy test       — проверить соединение и выходной IP"
Write-Host "  antigravity-proxy status            — проверить статус прокси-сессии и Kill Switch"
Write-Host "  antigravity-proxy kill-switch on|off — включить/выключить Kill Switch (вкл по умолчанию)"
Write-Host "  antigravity-proxy uninstall         — удалить обёртку Antigravity 2.0"
