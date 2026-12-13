#!/usr/bin/env bash
set -euo pipefail

# Antigravity 2.0 & VS Code 2.0 — Cross-Platform Installer (macOS & Linux)
# Author: KRISCO (Culture Of AI)
# Usage: curl -fsSL https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.sh | bash

REPO="${ANTIGRAVITY_PROXY_REPO:-kriscokitchen/antigravity2.0}"
VERSION="${ANTIGRAVITY_PROXY_VERSION:-latest}"
BIN_DIR="${HOME}/.local/bin"
CLI_TARGET="${BIN_DIR}/antigravity-proxy"

OS_RAW="$(uname -s)"
ARCH_RAW="$(uname -m)"

case "${OS_RAW}" in
  Darwin) OS="darwin" ;;
  Linux)  OS="linux" ;;
  *)
    echo "Ошибка: неподдерживаемая ОС (${OS_RAW}). Для Windows используйте install.ps1 в PowerShell."
    exit 1
    ;;
esac

case "${ARCH_RAW}" in
  arm64|aarch64) ARCH="arm64" ;;
  x86_64|amd64)  ARCH="amd64" ;;
  *)
    echo "Ошибка: неподдерживаемая архитектура (${ARCH_RAW})."
    exit 1
    ;;
esac

ASSET_NAME="antigravity-proxy-${OS}-${ARCH}"
if [ "${VERSION}" = "latest" ]; then
  DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${ASSET_NAME}"
else
  DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET_NAME}"
fi

echo "=== Antigravity 2.0 & VS Code 2.0 — Установка (${OS}/${ARCH}) ==="
echo ""

mkdir -p "${BIN_DIR}"

# 1. Obtain binary: local dist -> local go build -> GitHub Releases download
SCRIPT_DIR=""
if [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

if [ -n "${SCRIPT_DIR}" ] && [ -f "${SCRIPT_DIR}/dist/${ASSET_NAME}" ]; then
  echo "Использую локальный бинарник: ${SCRIPT_DIR}/dist/${ASSET_NAME}"
  cp "${SCRIPT_DIR}/dist/${ASSET_NAME}" "${CLI_TARGET}"
elif [ -n "${SCRIPT_DIR}" ] && [ -f "${SCRIPT_DIR}/go.mod" ] && command -v go >/dev/null 2>&1; then
  echo "Собираю бинарник локально через Go..."
  (cd "${SCRIPT_DIR}" && go build -ldflags="-s -w" -o "${CLI_TARGET}" ./cmd/antigravity-proxy)
else
  echo "Скачиваю ${ASSET_NAME} из GitHub Releases (${REPO})..."
  if ! curl -fsSL "${DOWNLOAD_URL}" -o "${CLI_TARGET}"; then
    echo "Ошибка: не удалось скачать ${DOWNLOAD_URL}."
    echo "Проверьте, что релиз опубликован в публичном репозитории ${REPO} (или задайте ANTIGRAVITY_PROXY_REPO)."
    exit 1
  fi
fi

chmod 755 "${CLI_TARGET}"

# Ad-hoc sign on macOS so Apple Silicon never SIGKILLs the binary
if [ "${OS}" = "darwin" ] && command -v codesign >/dev/null 2>&1; then
  codesign --force --sign - "${CLI_TARGET}" >/dev/null 2>&1 || true
fi

build_macos_bundle() {
  local app_name="$1"
  local bundle_id="$2"
  local target_flag="$3"
  local icon_src="$4"
  local app_base="$5"

  local app_dest="${app_base}/${app_name}.app"
  rm -rf "${app_dest}"
  mkdir -p "${app_dest}/Contents/MacOS" "${app_dest}/Contents/Resources"

  if [ -n "${icon_src}" ] && [ -f "${icon_src}" ]; then
    cp "${icon_src}" "${app_dest}/Contents/Resources/icon.icns"
  fi

  cat > "${app_dest}/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDisplayName</key>
  <string>${app_name}</string>
  <key>CFBundleName</key>
  <string>${app_name}</string>
  <key>CFBundleExecutable</key>
  <string>launcher</string>
  <key>CFBundleIconFile</key>
  <string>icon.icns</string>
  <key>CFBundleIdentifier</key>
  <string>${bundle_id}</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>2.2.1</string>
  <key>CFBundleVersion</key>
  <string>4</string>
  <key>LSMinimumSystemVersion</key>
  <string>13.0</string>
  <key>LSUIElement</key>
  <true/>
</dict>
</plist>
PLIST

  cat > "${app_dest}/Contents/MacOS/launcher" <<EOF
#!/usr/bin/env bash
mkdir -p "\${HOME}/.config/antigravity-proxy"
exec "${CLI_TARGET}" launch --target ${target_flag} --gui "\$@" >> "\${HOME}/.config/antigravity-proxy/boot.log" 2>&1
EOF
  chmod 755 "${app_dest}/Contents/MacOS/launcher"
  touch "${app_dest}"
  echo "Установлено приложение: ${app_dest}"
}

# 2. Create OS-native app bundles / desktop entries for every detected editor
if [ "${OS}" = "darwin" ]; then
  if [ -w "/Applications" ]; then
    APP_BASE="/Applications"
  else
    mkdir -p "${HOME}/Applications"
    APP_BASE="${HOME}/Applications"
  fi

  rm -rf "${APP_BASE}/Antigravity Proxy.app"

  AGY_ICON=""
  AGY_FOUND=0
  for candidate in "/Applications/Antigravity.app" "${HOME}/Applications/Antigravity.app" "${HOME}/Desktop/Antigravity.app"; do
    if [ -d "${candidate}" ]; then
      AGY_FOUND=1
      if [ -f "${candidate}/Contents/Resources/icon.icns" ]; then
        AGY_ICON="${candidate}/Contents/Resources/icon.icns"
      fi
      break
    fi
  done

  VSCODE_ICON=""
  VSCODE_FOUND=0
  for candidate in "/Applications/Visual Studio Code.app" "${HOME}/Applications/Visual Studio Code.app" "${HOME}/Desktop/Visual Studio Code.app"; do
    if [ -d "${candidate}" ]; then
      VSCODE_FOUND=1
      if [ -f "${candidate}/Contents/Resources/Code.icns" ]; then
        VSCODE_ICON="${candidate}/Contents/Resources/Code.icns"
      fi
      break
    fi
  done

  if [ "${AGY_FOUND}" = "1" ] || [ "${VSCODE_FOUND}" = "0" ]; then
    build_macos_bundle "Antigravity 2.0" "com.krisco.antigravity-2-0" "antigravity" "${AGY_ICON}" "${APP_BASE}"
  fi
  if [ "${VSCODE_FOUND}" = "1" ]; then
    build_macos_bundle "VS Code 2.0" "com.krisco.vscode-2-0" "vscode" "${VSCODE_ICON}" "${APP_BASE}"
  fi
else
  APPS_DIR="${HOME}/.local/share/applications"
  mkdir -p "${APPS_DIR}"

  cat > "${APPS_DIR}/antigravity-2-0.desktop" <<EOF
[Desktop Entry]
Name=Antigravity 2.0
Comment=Launch Antigravity through configured proxy
Exec=${CLI_TARGET} launch --target antigravity --gui %U
Icon=antigravity
Terminal=false
Type=Application
Categories=Development;IDE;
EOF
  chmod 644 "${APPS_DIR}/antigravity-2-0.desktop"
  echo "Создан ярлык: ${APPS_DIR}/antigravity-2-0.desktop"

  if command -v code >/dev/null 2>&1 || [ -f "/usr/share/code/code" ] || [ -f "/usr/bin/code" ]; then
    cat > "${APPS_DIR}/vs-code-2-0.desktop" <<EOF
[Desktop Entry]
Name=VS Code 2.0
Comment=Launch Visual Studio Code through configured proxy
Exec=${CLI_TARGET} launch --target vscode --gui %U
Icon=vscode
Terminal=false
Type=Application
Categories=Development;IDE;
EOF
    chmod 644 "${APPS_DIR}/vs-code-2-0.desktop"
    echo "Создан ярлык: ${APPS_DIR}/vs-code-2-0.desktop"
  fi

  command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "${APPS_DIR}" >/dev/null 2>&1 || true
fi

echo "Установлена CLI-команда: ${CLI_TARGET}"
echo ""

# 3. Interactive proxy configuration (read from /dev/tty when piped through curl | bash)
if [ "${1:-}" != "--skip-config" ]; then
  if [ -t 0 ]; then
    "${CLI_TARGET}" config
  elif [ -r /dev/tty ]; then
    "${CLI_TARGET}" config </dev/tty
  else
    echo "Настройте прокси командой: ${CLI_TARGET} config"
  fi
fi

echo ""
echo "Готово! Запускайте «Antigravity 2.0» и/или «VS Code 2.0»."
echo "Полезные команды:"
echo "  antigravity-proxy config             — изменить прокси"
echo "  antigravity-proxy test               — проверить соединение и выходной IP"
echo "  antigravity-proxy status             — проверить статус прокси-сессий и Kill Switch"
echo "  antigravity-proxy kill-switch on|off — включить/выключить Kill Switch (вкл по умолчанию)"
echo "  antigravity-proxy uninstall          — удалить обёртки Antigravity 2.0 и VS Code 2.0"
if [[ ":${PATH}:" != *":${BIN_DIR}:"* ]]; then
  echo ""
  echo "Подсказка: добавьте ~/.local/bin в PATH:"
  echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
fi
