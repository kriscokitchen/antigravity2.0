# Чеклист созвона: Antigravity 2.0 и VS Code 2.0

Сверено с `main` (коммит `05d4da5`) и релизом `v2.2.1` от 13.12.2026. Связанные записи книги: 07 (гео и прокси), 08 (обёртка), 09 (работа), 11 (промт-диагност).

## Что это за обёртка

`kriscokitchen/antigravity2.0` — не скилл для агента, а установщик и локальный лаунчер для официальных Antigravity и VS Code.

- Ставит рядом ярлыки **Antigravity 2.0** и **VS Code 2.0** (на macOS — `.app`, на Windows — ярлыки на рабочем столе и в «Пуске», на Linux — `.desktop`). Оригинальные приложения не трогает: подпись, аккаунт, чаты, расширения и автообновления остаются на месте.
- Поднимает локальный мост `127.0.0.1:<порт>` и ведёт трафик редактора через ваш прокси: `SOCKS5` (RFC 1928 + RFC 1929, удалённый DNS) или `HTTP` CONNECT с Basic-авторизацией.
- Конфиг прокси общий на оба редактора, их можно держать открытыми одновременно.
- Kill Switch включён по умолчанию: перед запуском проверяет `www.gstatic.com:443` через прокси; в работе проверяет каждые 20 секунд и после двух сбоев подряд рвёт соединения и закрывает редактор.
- Прокси настраивается командой `antigravity-proxy config`: пароль вводится в терминале и хранится локально в `~/.config/antigravity-proxy/config.json` с правами `600` (на Windows — `%APPDATA%\antigravity-proxy\config.json`).
- Чего не делает: не меняет страну аккаунта, не лечит бан аккаунта, не включает VPN на весь компьютер (остальной интернет идёт напрямую) и не работает без прокси.

Агент для установки не нужен: установщик сам скачивает бинарник из GitHub Releases, находит редакторы, создаёт ярлыки и спрашивает прокси. Агент нужен только для проверки и диагностики, если что-то не завелось.

## Когда давать ссылку и когда рано

| Можно давать | Рано или нельзя |
|---|---|
| Официальный Antigravity и/или VS Code уже установлены и открываются | Редактор ещё не установлен — сначала официальное приложение |
| Есть личный IPv4-прокси: `SOCKS5` (предпочтительно) или `HTTP`, с логином и паролем | Нет прокси, либо прокси общий, IPv6 или ротируемый |
| Страна выхода совпадает со страной Google-аккаунта (проверка из записи 07) | Страна выхода и аккаунта не совпадают — сначала разобраться со страной |
| Решено, как быть с VPN: выключен полностью или настроен Split Tunneling | Человек ждёт, что пароль от прокси введёт агент или ведущий |
| Человек сам вводит URL прокси в своём терминале | Пароль от прокси собираются присылать в чат |

Когда что давать:

| Момент | Что дать |
|---|---|
| До созвона | Ссылку на репозиторий и `GUIDE.md`; попросить поставить официальные редакторы; держать под рукой URL прокси (не присылать в чат) |
| На созвоне, после проверки готовности | Команду установки под его ОС (шаг 3) |
| Если установка или запуск не завелись | Промт-диагност (раздел «Промты агенту») |
| После успешного запуска | Список ежедневных команд и правила из шага 7 |

## Чеклист созвона

### До созвона

- [ ] Узнать ОС и архитектуру: macOS Apple Silicon или Intel, Windows 10/11 x64 или ARM64, Linux x64 или ARM64.
- [ ] Проверить, что релиз доступен: `https://github.com/kriscokitchen/antigravity2.0/releases/latest` (на 17.12.2026 — `v2.2.1`).
- [ ] Попросить человека заранее поставить официальные Antigravity и/или VS Code и открыть их хотя бы раз.
- [ ] Попросить держать под рукой URL прокси (не присылать в чат): `socks5://login:password@ip:port` или `http://login:password@ip:port`.
- [ ] Спросить про VPN: выключен совсем или нужен параллельно для браузера.
- [ ] Проверить, что в `settings.json` редакторов нет строки `http.proxy` (обёртка предупредит и сама).

### Шаг 1. Редакторы

- [ ] Официальные Antigravity и/или VS Code установлены.
- [ ] Обычные редакторы закрыты перед первым запуском 2.0: если оригинал уже открыт, обёртка предложит перезапуск, но чище закрыть заранее.

### Шаг 2. Прокси и страна

- [ ] Прокси индивидуальный IPv4, Европа с низким пингом, безлимитный трафик; если провайдер дал оба порта — берём `SOCKS5`.
- [ ] Страна аккаунта: открыть `https://policies.google.com/terms?hl=en`, войти именно в проверяемый Google-аккаунт и посмотреть строку `Country version: ...` вверху страницы. Без входа страница показывает страну текущего соединения, а не аккаунта (официальная сноска `country version`; Antigravity FAQ ссылается на эту же страницу). Если страна не та — запрос на смену региона: `https://policies.google.com/country-association-form`.
- [ ] Страна выхода совпадает со страной Google-аккаунта: две проверки из записи 07 (YouTube `"GL":"NL"` и `Country version: Netherlands` в условиях Google). Пароль в команды и историю shell не вставлять.

### Шаг 3. Установка

macOS и Linux (Терминал):

```bash
curl -fsSL https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.ps1 | iex
```

Что должно появиться:

- [ ] `=== Antigravity 2.0 & VS Code 2.0 — Установка (darwin/arm64) ===` (или `windows/amd64`, `linux/amd64`).
- [ ] `Установлено приложение: /Applications/Antigravity 2.0.app` (если `/Applications` недоступна для записи — `~/Applications/Antigravity 2.0.app`); при найденном VS Code — ещё и `VS Code 2.0.app`.
- [ ] `Установлена CLI-команда: .../.local/bin/antigravity-proxy`.
- [ ] Запрос `Proxy URL:` — вставить URL прокси или нажать Enter и ввести по шагам (протокол, IP, порт, логин, пароль).
- [ ] `OK! Выходной IP: ... (задержка ... мс)` и `Конфиг сохранён в ...`.
- [ ] Если написало `Внимание: тест не прошёл` — не сохранять (`N`), проверить прокси и повторить `antigravity-proxy config`.
- [ ] Если написало `найден конфликтный http.proxy в ...` — удалить строку `http.proxy` из указанного `settings.json`.
- [ ] macOS: если `antigravity-proxy: command not found`, добавить PATH:
  ```bash
  echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
  ```
- [ ] Windows: закрыть и заново открыть PowerShell, чтобы подхватился PATH. Linux: если нет пункта «VS Code 2.0» — проверить, что команда `code` есть в PATH.

### Шаг 4. Приёмка команд

```bash
antigravity-proxy version
antigravity-proxy test
antigravity-proxy status
antigravity-proxy kill-switch
```

- [ ] `version` → `antigravity-proxy 2.2.1 (KRISCO / Culture Of AI)`.
- [ ] `test` → `OK | Выходной IP: ... | Задержка: ... мс`.
- [ ] `status` → `Конфиг: socks5://login:***@ip:port (...)`, `Kill Switch: ВКЛ`, строки редакторов `не запущен`.
- [ ] `kill-switch` → `Kill Switch: ВКЛЮЧЁН`.

### Шаг 5. Запуск и проверка

- [ ] Открыть «Antigravity 2.0»: Spotlight или `/Applications` на macOS, «Пуск» или рабочий стол на Windows, меню приложений на Linux.
- [ ] Если был открыт обычный редактор: в диалоге «Обычный Antigravity уже запущен без прокси...» нажать «Перезапустить через Proxy».
- [ ] `antigravity-proxy status` → `Antigravity 2.0: ЗАПУЩЕН через прокси (PID ..., мост 127.0.0.1:..., Kill Switch: ВКЛ)`.
- [ ] В редакторе: войти в аккаунт и отправить тестовое сообщение агенту.
- [ ] Если установлен VS Code: открыть «VS Code 2.0», повторить `status` — обе строки `ЗАПУЩЕН`; оба редактора могут работать одновременно.
- [ ] Объяснить: если прокси упадёт во время работы, Kill Switch закроет редактор с уведомлением, чтобы трафик не ушёл напрямую. Лечится `antigravity-proxy test` и повторным запуском 2.0.
- [ ] Лог для диагностики: `~/.config/antigravity-proxy/launcher.log` (на Windows `%APPDATA%\antigravity-proxy\launcher.log`), у `.app` на macOS ещё `boot.log` рядом. `config.json` не открывать и не показывать.

### Шаг 6. VPN

Режим A — без VPN (основной):

- [ ] macOS: «Системные настройки → VPN → i» → выключить «Подключаться по запросу» → полностью закрыть клиент (`Cmd + Q`).
- [ ] Windows и Linux: выйти из клиента через трей (`Quit` / `Exit`).
- [ ] Причина: зависший TUN-интерфейс даёт `i/o timeout` при старте.

Режим B — VPN параллельно (браузер через VPN, редакторы через прокси):

- [ ] В маршрутизации / Split Tunneling добавить IP прокси в список Direct / «Напрямую» как `x.x.x.x/32`.
- [ ] Порядок правил: `Block → Direct → Proxy`.
- [ ] При включённом VPN: `antigravity-proxy test` → `OK`.

### Шаг 7. Что сказать на прощание

- [ ] Каждый день открывать только «Antigravity 2.0» и «VS Code 2.0», не оригиналы.
- [ ] Если оригинал уже открыт без прокси — закрыть и открыть 2.0 (или согласиться на перезапуск через прокси).
- [ ] Команды: `antigravity-proxy test` и `status` — проверить; `config` — сменить прокси; `kill-switch on|off` — управлять Kill Switch; `uninstall` — снять обёртки (оригиналы останутся, про конфиг и логи спросит).
- [ ] Не прописывать `http.proxy` в `settings.json` редакторов.
- [ ] Пароль от прокси никому не пересылать и в чат агента не вставлять.

## Промты агенту

Для штатной установки агент не нужен: всё делает установщик. Промты ниже — на случаи, когда агент с доступом к терминалу сам проверяет компьютер и ставит обёртку, чинит сбой, проверяет готовность или принимает результат.

### Полный цикл: проверь и установи (основной промт для агента с терминалом)

```text
Ты — инженер настройки среды Culture of AI. Проверь мой компьютер по чеклисту Antigravity 2.0 / VS Code 2.0 (репозиторий kriscokitchen/antigravity2.0, файл CHECKLIST.md) и установи обёртку, если её ещё нет.

Правила:
1. Факт — только вывод команды. Нет вывода — «не проверено».
2. Один шаг — одно изменение. Перед изменением скажи, что делаешь и как откатить; после — проверь результат.
3. Только чтение и установка обёртки. Без sudo. Не устанавливай сам Antigravity, VS Code, VPN и не меняй систему или GUI без моего подтверждения: если чего-то не хватает — скажи что именно и дай официальную ссылку.
4. Никогда не проси у меня пароль от прокси и не вставляй URL прокси в чат, команды или аргументы процессов. Не открывай и не выводи ~/.config/antigravity-proxy/config.json (на Windows — %APPDATA%\antigravity-proxy\config.json): там пароль. Настройку прокси (antigravity-proxy config) я выполняю сам в своём терминале.
5. Не отключай Kill Switch. Не входи в мои аккаунты.
6. Если данных не хватает или шаг неоднозначен — остановись и спроси.

Сначала только чтение, без изменений. Выдай короткий отчёт «что готово / что мешает»:
- ОС и архитектура.
- Установлены ли официальные Antigravity и VS Code, запущены ли они сейчас.
- Активен ли VPN или TUN-интерфейс.
- Есть ли antigravity-proxy в PATH; если обёртка уже стоит — покажи вывод antigravity-proxy version, status и kill-switch (test — только если конфиг уже настроен).
- Есть ли строка http.proxy в settings.json редакторов.
- Доступны ли github.com и релиз https://github.com/kriscokitchen/antigravity2.0/releases/latest.
- Есть ли ~/.local/bin в PATH.
- Напомни мне проверить страну аккаунта: https://policies.google.com/terms?hl=en под моим аккаунтом, строка Country version; она должна совпадать со страной выхода прокси (запись 07).

Если официальные редакторы не установлены — остановись, скажи какие нужны (Antigravity: https://antigravity.google, VS Code: https://code.visualstudio.com) и жди моего подтверждения.

Если всё готово и обёртки ещё нет — установи её:
- macOS/Linux: curl -fsSL https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.sh | bash -s -- --skip-config
- Windows: irm https://raw.githubusercontent.com/kriscokitchen/antigravity2.0/main/install.ps1 | iex (установщик сам вызовет antigravity-proxy config; без терминала он выдаст ошибку формата — это нормально, проверь, что бинарник и ярлыки созданы)
Прокси не вводи. Проверь, что созданы ярлыки «Antigravity 2.0» и/или «VS Code 2.0» и CLI antigravity-proxy на месте (если команда ещё не находится: ~/.local/bin/antigravity-proxy на macOS/Linux, %LOCALAPPDATA%\antigravity-proxy\antigravity-proxy.exe на Windows). Если ~/.local/bin не в PATH — с моего подтверждения добавь export PATH="$HOME/.local/bin:$PATH" в ~/.zshrc или используй полный путь.

Затем остановись и скажи мне:
1) открыть свой терминал или PowerShell и выполнить antigravity-proxy config, вставив URL прокси (Windows: новый PowerShell, чтобы подхватился PATH);
2) полностью закрыть VPN-клиент (Cmd+Q на macOS, Exit из трея на Windows/Linux) либо настроить Split Tunneling: IP прокси в Direct как ip/32, порядок правил Block → Direct → Proxy;
3) написать тебе «готово».

Когда я напишу «готово» — проверь и покажи итог без вывода паролей:
- antigravity-proxy version
- antigravity-proxy test (OK | Выходной IP | Задержка)
- antigravity-proxy status (Kill Switch: ВКЛ, редакторы не запущены)
- antigravity-proxy kill-switch
- если есть конфликт http.proxy — скажи удалить строку из settings.json.
Потом скажи мне открыть ярлык «Antigravity 2.0» (и «VS Code 2.0», если установлен), при вопросе про уже открытый редактор нажать «Перезапустить через Proxy», войти в аккаунт и отправить тестовое сообщение агенту. После запуска снова прогони antigravity-proxy status и покажи строки «ЗАПУЩЕН через прокси» и «Kill Switch: ВКЛ».

Если что-то не работает — только чтение: ОС, PATH, antigravity-proxy status и test, строку http.proxy в settings.json, последние строки ~/.config/antigravity-proxy/launcher.log (на Windows — %APPDATA%\antigravity-proxy\launcher.log). Назови причину и дай один точный шаг фикса с проверкой.
```

### Если обёртка не завелась (короткий промт-диагност)

Вставить агенту с доступом к терминалу (OpenCode, Claude Code, Codex CLI и похожие):

```text
Помоги починить установку Antigravity 2.0 / VS Code 2.0 (kriscokitchen/antigravity2.0). Сначала только чтение без sudo и без вывода паролей: проверь ОС, PATH, antigravity-proxy status и test, строку http.proxy в settings.json и последние строки ~/.config/antigravity-proxy/launcher.log (на Windows — %APPDATA%\antigravity-proxy\launcher.log). Не открывай и не выводи ~/.config/antigravity-proxy/config.json — там пароль от прокси. Покажи причину и дай один точный шаг фикса с проверкой.
```

Если агент в обычном чате без терминала (ChatGPT, Claude, Gemini в браузере):

```text
Помоги починить установку Antigravity 2.0 / VS Code 2.0 (kriscokitchen/antigravity2.0) на [macOS / Windows]. У меня обычный чат без доступа к терминалу: давай по одной команде, я выполняю и присылаю вывод. Только чтение, без sudo и без паролей. Не проси открыть config.json — там пароль от прокси. Проверь по выводу ОС и PATH, antigravity-proxy status и test, строку http.proxy в settings.json. Покажи причину и дай один точный шаг фикса с проверкой.
```

### Проверка готовности до установки (по желанию)

```text
Проверь готовность моего компьютера к установке Antigravity 2.0 / VS Code 2.0 (kriscokitchen/antigravity2.0). Только чтение, без sudo, без установки и без вывода паролей. Проверь ОС и архитектуру, установлены ли официальные Antigravity и VS Code, есть ли ~/.local/bin в PATH, запущен ли VPN-клиент или TUN-интерфейс, есть ли строка http.proxy в settings.json, открывается ли github.com. Ничего не меняй. Выдай короткий список: что готово, что мешает и один следующий шаг.
```

### Приёмка после установки (по желанию)

```text
Проверь приёмку Antigravity 2.0 / VS Code 2.0 (kriscokitchen/antigravity2.0). Только чтение, без sudo и без паролей: покажи вывод antigravity-proxy version, status, test и kill-switch. Скажи, что подтверждено, а что нет, и что проверить в самом редакторе.
```

### Границы для агента

- Можно: `antigravity-proxy version`, `status`, `test`, `kill-switch` (без аргументов), чтение `settings.json` на строку `http.proxy`, чтение `launcher.log`.
- Нельзя: открывать и выводить `config.json` (там пароль открытым текстом), просить пароль в чат, запускать `antigravity-proxy config --url ...` с паролем в аргументах, выполнять `sudo`, менять систему без объяснения шага.
- Если для фикса нужен `antigravity-proxy config` — человек выполняет его сам в своём терминале.

## Частые сбои

| Симптом | Причина | Что делать |
|---|---|---|
| `antigravity-proxy: command not found` | `~/.local/bin` не в PATH | macOS: добавить `export PATH="$HOME/.local/bin:$PATH"` в `~/.zshrc`; Windows: открыть новый PowerShell |
| `Kill Switch заблокировал запуск: прокси ... не отвечает` или `i/o timeout` | Прокси недоступен или висит TUN от VPN | Полностью закрыть VPN-клиент (`Cmd + Q` / `Exit` из трея), прогнать `antigravity-proxy test`; если HTTP-порт не отвечает — попробовать `SOCKS5` |
| «Обычный Antigravity уже запущен без прокси» | Single-instance lock Electron | Нажать «Перезапустить через Proxy» |
| `найден конфликтный http.proxy в ...` | Старая ручная настройка прокси в редакторе | Удалить `http.proxy` из `settings.json` |
| `Не найден установленный Antigravity` | Официальное приложение не установлено или путь не найден | Установить официальный Antigravity, затем `antigravity-proxy config` |
| `Kill Switch сработал: прокси ... перестал отвечать` | Прокси упал во время работы | `antigravity-proxy test`; после восстановления прокси заново открыть 2.0 |
| Нет ярлыка «VS Code 2.0» | Официальный VS Code не найден | macOS: проверить `/Applications`, `~/Applications`, `~/Desktop`; Linux: проверить, что `code` в PATH |
| `Ошибка формата` при `config` | URL не по шаблону | Формат: `socks5://login:password@ip:port` или `http://login:password@ip:port` |
