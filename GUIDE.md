# Antigravity 2.0 — Инструкция для коллег

> Проект: **KRISCO / Culture Of AI**

## Что это такое
**Antigravity 2.0** — лёгкая обёртка вокруг официального приложения Antigravity. Она не изменяет оригинальный бинарник и сохраняет все чаты, аккаунт и автообновления, но направляет трафик Antigravity (интерфейс, авторизацию и ИИ-агентов) через ваш прокси.

## Перед установкой
1. Установите официальный **Antigravity**.
2. Подготовьте индивидуальный **IPv4-прокси** (рекомендуем `socks5://login:password@ip:port`, также поддерживается `http://...`).

## Установка одной командой

**macOS / Linux (Терминал):**
```bash
curl -fsSL https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.sh | bash
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.ps1 | iex
```

Скрипт найдёт установленный Antigravity, запросит прокси, проверит соединение (покажет выходной IP и задержку) и создаст приложение/ярлык **Antigravity 2.0**.

## Ежедневный запуск и проверка
- Открывайте **Antigravity 2.0** через Spotlight / `/Applications` (macOS), Рабочий стол / Пуск (Windows) или меню приложений (Linux).
- Если обычный Antigravity уже запущен без прокси — подтвердите перезапуск в диалоговом окне.
- Проверка статуса: `antigravity-proxy status`
- Проверка прокси и выходного IP: `antigravity-proxy test`
- Смена прокси: `antigravity-proxy config`
- Удаление: `antigravity-proxy uninstall`

## VPN и важные нюансы
- **Системный VPN не нужен** — лучше выключить его, чтобы не было двойной задержки и конфликтов с Kill Switch / TUN-режимом.
- **SOCKS5 предпочтительнее HTTP-порта** (если провайдер выдал оба порта).
- **Удалите `http.proxy` из `settings.json`**, если раньше прописывали прокси вручную внутри IDE.
- **Пароль от прокси хранится только локально** (`chmod 600` на macOS/Linux, профиль пользователя на Windows) и не передаётся в аргументы процесса.
