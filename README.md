# Antigravity 2.0 & VS Code 2.0 (Proxy Launcher)

Кроссплатформенный лаунчер для запуска официальных **Google Antigravity** и **Visual Studio Code** через любой HTTP или SOCKS5 прокси (включая прокси с авторизацией `login:password`) без модификации самих приложений и без потери качества моделей.

Разработано **KRISCO / Culture Of AI**.

## Возможности
- **Работает сразу для Antigravity и VS Code**: установщик сам находит установленные редакторы и создаёт отдельные иконки **Antigravity 2.0** и **VS Code 2.0** с общим конфигом прокси (можно держать открытыми одновременно).
- **Не трогает оригинальные приложения**: цифровая подпись, Keychain, чаты, расширения и автообновления полностью сохраняются.
- **Встроенный локальный HTTP CONNECT мост (`127.0.0.1:<port>`)**:
  - Поддерживает upstream **SOCKS5** (RFC 1928 + RFC 1929 `login:password`, удалённый DNS без утечек) и **HTTP** (`Proxy-Authorization: Basic`).
  - Решает ограничение Chromium (который не поддерживает `user:pass` в `--proxy-server` и SOCKS5-авторизацию) и `grpc-go` (`language_server`, которому нужен HTTP CONNECT).
- **Единый статический бинарник (Go stdlib, 0 зависимостей)** для macOS (ARM64/Intel), Windows (x64/ARM64) и Linux (x64/ARM64).
- **Умная обработка single-instance lock**: если обычный Antigravity уже запущен без прокси, предлагает перезапустить его через прокси.
- **Pre-flight проверка** при установке и запуске (показывает выходной IP и задержку).
- **Встроенный Kill Switch (включён по умолчанию)**:
  - Блокирует запуск, если прокси недоступен.
  - Блокирует прямой DNS-выход Chromium мимо прокси (`--host-resolver-rules`).
  - В фоне следит за состоянием прокси: при падении (2 провала проверки подряд) мгновенно рвёт все активные соединения моста, останавливает Antigravity и показывает уведомление, чтобы трафик не ушёл напрямую.
- **Защита от утечек**: `--disable-quic`, `--force-webrtc-ip-handling-policy=disable_non_proxied_udp`, `NO_PROXY=localhost,127.0.0.1,::1,.local`, креды хранятся локально (`chmod 600`) и никогда не передаются в аргументы процесса.

## Быстрая установка

### macOS и Linux
```bash
curl -fsSL https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.sh | bash
```

### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.ps1 | iex
```

## Команды CLI
- `antigravity-proxy config` — настроить или сменить прокси
- `antigravity-proxy test` — проверить соединение и выходной IP
- `antigravity-proxy status` — проверить статус текущей сессии и Kill Switch
- `antigravity-proxy kill-switch on|off` — включить или выключить Kill Switch (по умолчанию включён)
- `antigravity-proxy uninstall` — полностью удалить **Antigravity 2.0**

## Сборка и релиз
1. Запушьте репозиторий на GitHub (и замените `<org>/antigravity-proxy` в `install.sh`, `install.ps1`, `README.md`, `GUIDE.md` на ваш реальный `owner/repo`).
2. Создайте тег и отправьте его:
   ```bash
   git tag v2.0.0
   git push origin v2.0.0
   ```
3. GitHub Actions (`.github/workflows/release.yml`) автоматически соберёт бинарники под macOS, Windows и Linux и опубликует GitHub Release.
