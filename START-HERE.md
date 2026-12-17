# С чего начать: Antigravity 2.0 и VS Code 2.0

Короткая инструкция для тех, у кого есть компьютер и VPN, а больше ничего. Сверено с релизом `v2.2.1` (13.12.2026). Полный чеклист созвона и промты агенту: [CHECKLIST.md](CHECKLIST.md).

## Сначала главное

VPN меняет IP, но не страну Google-аккаунта. Antigravity смотрит именно на страну аккаунта, поэтому начинаем не с прокси и не с установки, а с проверки аккаунта.

## Шаг 1. Проверь страну аккаунта

1. Открой `https://policies.google.com/terms?hl=en`.
2. Войди в тот Google-аккаунт, с которым будешь работать.
3. Найди вверху строку `Country version: ...`. Это страна, привязанная к аккаунту. Без входа страница показывает страну текущего соединения, а не аккаунта.
4. Сверь со списком стран Antigravity: `https://antigravity.google/docs/faq#what-is-google-antigravitys-geographical-availability`.

Если нужен только VS Code, страна Google-аккаунта не важна: переходи к шагу 2.

Если нужен Antigravity и в строке `Country version` стоит Россия (или другой страны нет в списке):

- Antigravity на этом аккаунте недоступен. VPN, прокси и обёртка этого не меняют: вход отклонит сам Google.
- Не покупай прокси и не устанавливай обёртку «ради Antigravity» — это не сработает.
- Официальные варианты: аккаунт, у которого страна уже поддерживается (например, рабочий или учебный, если он реально твой), либо официальный запрос на смену региона: `https://policies.google.com/country-association-form`. Гарантий нет.
- Покупка чужих аккаунтов, подмена страны и региональные трюки — не наш путь: это нарушает правила и создаёт риск для аккаунта.

Если страна поддерживается и аккаунт 18+, идём дальше.

## Шаг 2. Что понадобится

- Официальный Antigravity и/или VS Code.
- Личный IPv4-прокси: `SOCKS5` (предпочтительно) или `HTTP`, с логином и паролем, Европа с низким пингом, безлимитный трафик. Не общий, не IPv6, не ротируемый.
- VPN, который уже есть: либо полностью выключить, либо настроить Split Tunneling.
- 20–30 минут.

## Шаг 3. Поставь официальные редакторы

- Antigravity: `https://antigravity.google` (App и/или IDE).
- VS Code: `https://code.visualstudio.com`.
- Открой каждый хотя бы раз и закрой перед установкой обёртки. Входить в аккаунт пока не нужно.

## Шаг 4. Подготовь прокси и VPN

- Проверь, что прокси живой и это IPv4. Данные держи под рукой и никому не отправляй.
- VPN выключен полностью: на macOS «Системные настройки → VPN → i» → выключить «Подключаться по запросу» → `Cmd + Q`; на Windows и Linux выйти из клиента через трей (`Quit` / `Exit`).
- Или VPN параллельно: IP прокси в Direct / «Напрямую» как `x.x.x.x/32`, порядок правил `Block → Direct → Proxy`.

## Шаг 5. Установи обёртку

macOS и Linux (Терминал):

```bash
curl -fsSL https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.ps1 | iex
```

- Дождись ярлыков «Antigravity 2.0» и/или «VS Code 2.0» и строки `Установлена CLI-команда`.
- На запрос `Proxy URL:` вставь `socks5://login:password@ip:port` (или нажми Enter и введи по шагам). Пароль остаётся у тебя.
- Должно появиться `OK! Выходной IP: ...` и `Конфиг сохранён`.
- Если `antigravity-proxy: command not found`: добавь `export PATH="$HOME/.local/bin:$PATH"` в конфиг своей оболочки (`~/.zshrc` для zsh, `~/.bashrc` для bash) и открой новый терминал. На Windows просто открой новый PowerShell.
- Если появилось предупреждение про `http.proxy` — удали эту строку из `settings.json` редактора.

## Шаг 6. Проверь и запусти

```bash
antigravity-proxy version
antigravity-proxy test
antigravity-proxy status
antigravity-proxy kill-switch
```

- `test` → `OK | Выходной IP: ... | Задержка: ... мс`.
- `status` → `Kill Switch: ВКЛ`, редакторы `не запущен`.
- Открой «Antigravity 2.0» (или «VS Code 2.0») через Spotlight или `/Applications` на macOS, «Пуск» или рабочий стол на Windows, меню приложений на Linux.
- Если был открыт обычный редактор, в диалоге нажми «Перезапустить через Proxy».
- Войди в аккаунт и отправь тестовое сообщение агенту.
- Снова `antigravity-proxy status` → `ЗАПУЩЕН через прокси (... Kill Switch: ВКЛ)`.

## Шаг 7. Если что-то не так

| Симптом | Что делать |
|---|---|
| `antigravity-proxy: command not found` | Добавить `~/.local/bin` в PATH и открыть новый терминал |
| `Kill Switch заблокировал запуск` или `i/o timeout` | Полностью закрыть VPN-клиент, проверить `antigravity-proxy test`; если HTTP-порт не отвечает — попробовать `SOCKS5` |
| «Обычный Antigravity уже запущен без прокси» | Нажать «Перезапустить через Proxy» |
| `найден конфликтный http.proxy` | Удалить строку `http.proxy` из `settings.json` |
| `Kill Switch сработал` | Проверить прокси командой `test`, после восстановления заново открыть 2.0 |

Лог: `~/.config/antigravity-proxy/launcher.log` (на Windows `%APPDATA%\antigravity-proxy\launcher.log`). Не открывай `config.json` — там пароль от прокси. Полный разбор и промт агенту: [CHECKLIST.md](CHECKLIST.md).

## Каждый день

- Открывай только «Antigravity 2.0» и «VS Code 2.0», не оригиналы.
- При сомнении — `antigravity-proxy test` или `status`.
- Пароль от прокси не пересылай и в чат агенту не вставляй.
- Kill Switch не выключай.
- Если обёртка больше не нужна — `antigravity-proxy uninstall`; оригинальные редакторы останутся на месте.

## Границы

Обёртка не меняет страну аккаунта и не обходит правила сервисов. Списки стран, тарифы и требования меняются: перед оплатой и входом сверяйся с официальными страницами Antigravity и Google.
