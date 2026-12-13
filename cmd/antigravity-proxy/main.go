package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		return cmdLaunch(TargetAntigravity, false, nil)
	}

	switch args[0] {
	case "launch":
		fs := flag.NewFlagSet("launch", flag.ContinueOnError)
		gui := fs.Bool("gui", false, "Use native OS dialogs")
		target := fs.String("target", TargetAntigravity, "Target app: antigravity or vscode")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		return cmdLaunch(normalizeTarget(*target), *gui, fs.Args())
	case "vscode":
		fs := flag.NewFlagSet("vscode", flag.ContinueOnError)
		gui := fs.Bool("gui", false, "Use native OS dialogs")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		return cmdLaunch(TargetVSCode, *gui, fs.Args())
	case "config":
		fs := flag.NewFlagSet("config", flag.ContinueOnError)
		rawURL := fs.String("url", "", "Set proxy URL non-interactively")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		return cmdConfig(*rawURL)
	case "test":
		return cmdTest()
	case "status":
		return cmdStatus()
	case "kill-switch":
		return cmdKillSwitch(args[1:])
	case "uninstall":
		return cmdUninstall()
	case "version", "--version", "-v":
		fmt.Printf("antigravity-proxy %s (KRISCO / Culture Of AI)\n", AppVersion)
		return 0
	case "help", "--help", "-h":
		printUsage()
		return 0
	default:
		if strings.HasPrefix(args[0], "-") {
			fs := flag.NewFlagSet("launch", flag.ContinueOnError)
			gui := fs.Bool("gui", false, "Use native OS dialogs")
			target := fs.String("target", TargetAntigravity, "Target app: antigravity or vscode")
			if err := fs.Parse(args); err == nil {
				return cmdLaunch(normalizeTarget(*target), *gui, fs.Args())
			}
		}
		fmt.Fprintf(os.Stderr, "Неизвестная команда: %s\n\n", args[0])
		printUsage()
		return 2
	}
}

func printUsage() {
	fmt.Println(`Antigravity 2.0 & VS Code 2.0 — Proxy Launcher (KRISCO / Culture Of AI)

Использование:
  antigravity-proxy launch [--target antigravity|vscode] [--gui]
  antigravity-proxy vscode [--gui]       Быстрый запуск VS Code 2.0 через прокси
  antigravity-proxy config [--url …]     Настроить или сменить прокси
  antigravity-proxy test                 Проверить соединение и выходной IP
  antigravity-proxy status               Показать статус Antigravity 2.0 и VS Code 2.0
  antigravity-proxy kill-switch [on|off] Включить/выключить Kill Switch (вкл по умолчанию)
  antigravity-proxy uninstall            Удалить обёртки Antigravity 2.0 и VS Code 2.0
  antigravity-proxy version              Показать версию`)
}

func cmdConfig(urlArg string) int {
	fmt.Println("\n=== Antigravity 2.0 & VS Code 2.0 — Настройка прокси ===")
	reader := bufio.NewReader(os.Stdin)
	readLine := func(prompt string) string {
		fmt.Print(prompt)
		s, _ := reader.ReadString('\n')
		return strings.TrimSpace(s)
	}

	rawURL := strings.TrimSpace(urlArg)
	if rawURL == "" {
		fmt.Println("Вставьте готовый URL (например: socks5://login:pass@1.2.3.4:62987 или http://login:pass@1.2.3.4:8080)")
		fmt.Println("или нажмите Enter для пошагового ввода.")
		rawURL = readLine("Proxy URL: ")
		if rawURL == "" {
			proto := strings.ToLower(readLine("Протокол [socks5 / http] (по умолчанию socks5): "))
			if proto == "" {
				proto = "socks5"
			}
			host := readLine("IP или хост прокси: ")
			port := readLine("Порт: ")
			user := readLine("Логин (Enter если без авторизации): ")
			if user != "" {
				pass := readLine("Пароль: ")
				rawURL = fmt.Sprintf("%s://%s:%s@%s:%s", proto, user, pass, host, port)
			} else {
				rawURL = fmt.Sprintf("%s://%s:%s", proto, host, port)
			}
		}
	}

	up, err := ParseUpstreamProxy(rawURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка формата: %v\n", err)
		return 1
	}

	fmt.Printf("\nПроверяю соединение через %s ...\n", up.MaskedSummary())
	ip, ms, err := TestUpstreamProxy(up, 10*time.Second)
	if err != nil {
		fmt.Printf("Внимание: тест не прошёл (%v).\n", err)
		if urlArg == "" {
			ans := strings.ToLower(readLine("Всё равно сохранить этот прокси? [y/N]: "))
			if ans != "y" && ans != "yes" && ans != "д" && ans != "да" {
				fmt.Println("Отменено.")
				return 1
			}
		}
	} else {
		fmt.Printf("OK! Выходной IP: %s (задержка %d мс)\n", ip, ms)
	}

	if err := saveConfig(rawURL, ""); err != nil {
		fmt.Fprintf(os.Stderr, "Не удалось сохранить конфиг: %v\n", err)
		return 1
	}
	fmt.Printf("Конфиг сохранён в %s\n", configFile())

	for _, conflict := range checkConflictingEditorProxies() {
		fmt.Printf("\nВнимание: найден конфликтный http.proxy в %s.\n", conflict)
		fmt.Println("Удалите http.proxy из settings.json, чтобы он не перекрывал лаунчер.")
	}
	return 0
}

func cmdTest() int {
	cfg, err := loadConfig()
	if err != nil || cfg.ProxyURL == "" {
		fmt.Println("Прокси не настроен. Выполните: antigravity-proxy config")
		return 1
	}
	up, err := ParseUpstreamProxy(cfg.ProxyURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка конфига: %v\n", err)
		return 1
	}
	fmt.Printf("Тестирую %s ...\n", up.MaskedSummary())
	ip, ms, err := TestUpstreamProxy(up, 10*time.Second)
	if err != nil {
		fmt.Printf("FAIL | Ошибка: %v (%d мс)\n", err, ms)
		return 1
	}
	fmt.Printf("OK | Выходной IP: %s | Задержка: %d мс\n", ip, ms)
	return 0
}

func cmdKillSwitch(args []string) int {
	if len(args) == 0 {
		cfg, _ := loadConfig()
		if cfg.KillSwitchEnabled() {
			fmt.Println("Kill Switch: ВКЛЮЧЁН (при падении прокси приложение останавливается, прямой выход заблокирован)")
		} else {
			fmt.Println("Kill Switch: ВЫКЛЮЧЕН")
		}
		return 0
	}
	switch strings.ToLower(strings.TrimSpace(args[0])) {
	case "on", "1", "true", "вкл":
		if err := setKillSwitch(true); err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
			return 1
		}
		fmt.Println("Kill Switch: ВКЛЮЧЁН. Перезапустите Antigravity 2.0 / VS Code 2.0, чтобы применить.")
		return 0
	case "off", "0", "false", "выкл":
		if err := setKillSwitch(false); err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
			return 1
		}
		fmt.Println("Kill Switch: ВЫКЛЮЧЕН. Перезапустите Antigravity 2.0 / VS Code 2.0, чтобы применить.")
		return 0
	default:
		fmt.Fprintln(os.Stderr, "Использование: antigravity-proxy kill-switch [on|off]")
		return 2
	}
}

func printTargetStatus(target string) {
	label := targetDisplayName(target)
	if st, err := loadStateFor(target); err == nil && pidAlive(st.LauncherPID) && pidAlive(st.AppPID) {
		ksActive := "ВКЛ"
		if !st.KillSwitch {
			ksActive = "ВЫКЛ"
		}
		fmt.Printf("%s: ЗАПУЩЕН через прокси (PID %d, мост 127.0.0.1:%d, Kill Switch: %s)\n", label, st.AppPID, st.BridgePort, ksActive)
		return
	}
	if pids := findRunningAppPIDs(target); len(pids) > 0 {
		parts := make([]string, len(pids))
		for i, p := range pids {
			parts[i] = fmt.Sprintf("%d", p)
		}
		fmt.Printf("%s: %s запущен БЕЗ прокси (PID: %s)\n", label, targetOrigName(target), strings.Join(parts, ", "))
		return
	}
	fmt.Printf("%s: не запущен\n", label)
}

func cmdStatus() int {
	cfg, err := loadConfig()
	if err != nil || cfg.ProxyURL == "" {
		fmt.Println("Конфиг: не настроен")
	} else if up, err := ParseUpstreamProxy(cfg.ProxyURL); err == nil {
		ksLabel := "ВКЛ"
		if !cfg.KillSwitchEnabled() {
			ksLabel = "ВЫКЛ"
		}
		fmt.Printf("Конфиг: %s (%s)\n", up.MaskedSummary(), configFile())
		fmt.Printf("Kill Switch: %s\n", ksLabel)
	}
	printTargetStatus(TargetAntigravity)
	printTargetStatus(TargetVSCode)
	return 0
}

func cmdUninstall() int {
	fmt.Println("Удаление Antigravity 2.0 и VS Code 2.0...")
	for _, p := range platformUninstallPaths() {
		if _, err := os.Stat(p); err == nil {
			if err := os.RemoveAll(p); err == nil {
				fmt.Printf("  - удалено: %s\n", p)
			}
		}
	}
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("Удалить конфиг и логи (%s)? [y/N]: ", configDir())
	ans, _ := reader.ReadString('\n')
	ans = strings.ToLower(strings.TrimSpace(ans))
	if ans == "y" || ans == "yes" || ans == "д" || ans == "да" {
		_ = os.RemoveAll(configDir())
		fmt.Printf("  - удалено: %s\n", configDir())
	}
	fmt.Println("Готово.")
	return 0
}

func cmdLaunch(target string, gui bool, extraArgs []string) int {
	displayName := targetDisplayName(target)
	origName := targetOrigName(target)

	logger, lf := initLogger()
	if lf != nil {
		defer lf.Close()
	}

	cfg, err := loadConfig()
	for err != nil || cfg == nil || cfg.ProxyURL == "" {
		if gui {
			raw, ok := guiPromptProxy("")
			if !ok || strings.TrimSpace(raw) == "" {
				return 0
			}
			if saveErr := saveConfig(raw, ""); saveErr != nil {
				guiAlert(displayName+" — Ошибка", saveErr.Error(), []string{"OK"}, "OK")
				continue
			}
			cfg, err = loadConfig()
		} else {
			if rc := cmdConfig(""); rc != 0 {
				return rc
			}
			cfg, err = loadConfig()
		}
	}

	appBin := cfg.BinFor(target)
	if appBin == "" {
		appBin = detectAppBin(target)
	}
	if _, statErr := os.Stat(appBin); statErr != nil {
		appBin = detectAppBin(target)
	}
	if appBin == "" {
		msg := fmt.Sprintf("Не найден установленный %s.\nСначала установите официальное приложение %s.", origName, origName)
		logger.Println("ERROR:", msg)
		if gui {
			guiAlert(displayName, msg, []string{"OK"}, "OK")
		} else {
			fmt.Fprintln(os.Stderr, msg)
		}
		return 1
	}
	if _, statErr := os.Stat(appBin); statErr != nil {
		msg := fmt.Sprintf("Не найден %s по пути:\n%s\n\nСначала установите официальное приложение %s.", origName, appBin, origName)
		logger.Println("ERROR:", msg)
		if gui {
			guiAlert(displayName, msg, []string{"OK"}, "OK")
		} else {
			fmt.Fprintln(os.Stderr, msg)
		}
		return 1
	}

	// Single-instance check: already proxied?
	if st, stErr := loadStateFor(target); stErr == nil && pidAlive(st.LauncherPID) && pidAlive(st.AppPID) {
		logger.Printf("%s already active (PID %d); activating window.", displayName, st.AppPID)
		if len(extraArgs) > 0 {
			// Pass file/folder args to already-proxied instance
			_ = exec.Command(appBin, extraArgs...).Start()
		}
		activateAppWindow(target)
		return 0
	}

	// Single-instance check: running WITHOUT proxy?
	if existing := findRunningAppPIDs(target); len(existing) > 0 {
		logger.Printf("Unproxied %s already running (PIDs %v)", origName, existing)
		if gui {
			choice := guiAlert(
				displayName,
				fmt.Sprintf("Обычный %s уже запущен без прокси.\n\nИз-за блокировки Electron повторный запуск проигнорирует прокси. Закрыть текущий %s и перезапустить через прокси?", origName, origName),
				[]string{"Отмена", "Перезапустить через Proxy"},
				"Перезапустить через Proxy",
			)
			if choice != "Перезапустить через Proxy" {
				return 0
			}
		} else {
			reader := bufio.NewReader(os.Stdin)
			fmt.Printf("%s уже запущен без прокси. Перезапустить через прокси? [Y/n]: ", origName)
			ans, _ := reader.ReadString('\n')
			ans = strings.ToLower(strings.TrimSpace(ans))
			if ans == "n" || ans == "no" || ans == "н" || ans == "нет" {
				return 0
			}
		}
		if !quitRunningApp(target, 7*time.Second) {
			msg := fmt.Sprintf("Не удалось закрыть текущий %s. Закройте его вручную и повторите запуск.", origName)
			logger.Println("ERROR:", msg)
			if gui {
				guiAlert(displayName, msg, []string{"OK"}, "OK")
			} else {
				fmt.Fprintln(os.Stderr, msg)
			}
			return 1
		}
	}

	up, err := ParseUpstreamProxy(cfg.ProxyURL)
	if err != nil {
		logger.Printf("Invalid proxy config: %v", err)
		return 1
	}

	killSwitch := cfg.KillSwitchEnabled()

	// Pre-flight check against Google's gstatic.com:443 with 1 retry
	logger.Printf("[%s] Testing upstream proxy %s (kill_switch=%v) ...", target, up.MaskedSummary(), killSwitch)
	ms, testErr := PreFlightCheckUpstream(up, 8*time.Second)
	if testErr != nil {
		logger.Printf("[%s] Proxy pre-flight failed: %v", target, testErr)
		if gui {
			var buttons []string
			var msg string
			if killSwitch {
				buttons = []string{"Отмена", "Изменить прокси"}
				msg = fmt.Sprintf("Kill Switch заблокировал запуск: прокси %s не отвечает.\n\nОшибка: %v", up.MaskedSummary(), testErr)
			} else {
				buttons = []string{"Отмена", "Изменить прокси", "Запустить всё равно"}
				msg = fmt.Sprintf("Не удалось подключиться через %s.\n\nОшибка: %v", up.MaskedSummary(), testErr)
			}
			choice := guiAlert(displayName+" — Прокси недоступен", msg, buttons, "Изменить прокси")
			switch choice {
			case "Изменить прокси":
				if newURL, ok := guiPromptProxy(cfg.ProxyURL); ok && strings.TrimSpace(newURL) != "" {
					if saveErr := saveConfig(newURL, ""); saveErr != nil {
						guiAlert(displayName+" — Ошибка", saveErr.Error(), []string{"OK"}, "OK")
						return 1
					}
					return cmdLaunch(target, gui, extraArgs)
				}
				return 1
			case "Запустить всё равно":
				if killSwitch {
					return 1
				}
			default:
				return 1
			}
		} else {
			fmt.Fprintf(os.Stderr, "Kill Switch: прокси (%s) недоступен: %v\n", up.MaskedSummary(), testErr)
			return 1
		}
	} else {
		logger.Printf("[%s] Proxy pre-flight OK (%d ms)", target, ms)
	}

	probeTrigger := make(chan struct{}, 1)
	onUpstreamErr := func(err error) {
		if !killSwitch {
			return
		}
		logger.Printf("[%s] Bridge upstream error: %v", target, err)
		select {
		case probeTrigger <- struct{}{}:
		default:
		}
	}

	bridge := NewLocalBridge(
		up,
		func(host string, port int, count int64) {
			if count <= 25 || count%25 == 0 {
				logger.Printf("[%s] Proxied #%d: %s:%d", target, count, host, port)
			}
		},
		onUpstreamErr,
	)
	port, err := bridge.Start()
	if err != nil {
		logger.Printf("[%s] Failed to start local bridge: %v", target, err)
		return 1
	}
	defer bridge.Stop()

	localProxyURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	logger.Printf("[%s] Local bridge listening on %s -> %s", target, localProxyURL, up.MaskedSummary())

	env := os.Environ()
	setEnv := func(k, v string) {
		prefix := k + "="
		for i, kv := range env {
			if strings.HasPrefix(kv, prefix) {
				env[i] = prefix + v
				return
			}
		}
		env = append(env, prefix+v)
	}
	for _, k := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "GRPC_PROXY_EXP"} {
		setEnv(k, localProxyURL)
	}
	setEnv("NO_PROXY", NoProxyValue)
	setEnv("no_proxy", NoProxyValue)
	setEnv("NODE_USE_ENV_PROXY", "1")

	cmdArgs := []string{
		"--proxy-server=" + localProxyURL,
		"--proxy-bypass-list=" + ChromiumBypass,
		"--disable-quic",
		"--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
	}
	if killSwitch {
		cmdArgs = append(cmdArgs, "--host-resolver-rules="+ChromiumHostRules)
	}
	cmdArgs = append(cmdArgs, extraArgs...)

	cmd := exec.Command(appBin, cmdArgs...)
	cmd.Env = env

	logger.Printf("[%s] Spawning %s: %s %s", target, origName, appBin, strings.Join(cmdArgs, " "))
	if err := cmd.Start(); err != nil {
		logger.Printf("[%s] Failed to start %s: %v", target, origName, err)
		if gui {
			guiAlert(displayName+" — Ошибка запуска", err.Error(), []string{"OK"}, "OK")
		}
		return 1
	}

	saveStateFor(target, &State{
		LauncherPID: os.Getpid(),
		AppPID:      cmd.Process.Pid,
		BridgePort:  port,
		Upstream:    up.MaskedSummary(),
		KillSwitch:  killSwitch,
		StartedAt:   time.Now().Unix(),
	})
	defer clearStateFor(target)

	stopWatchdog := make(chan struct{})
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		select {
		case <-sigCh:
			if cmd.Process != nil {
				_ = cmd.Process.Signal(syscall.SIGTERM)
			}
		case <-stopWatchdog:
		}
	}()

	var killSwitchTriggered atomic.Bool
	if killSwitch {
		go func() {
			ticker := time.NewTicker(20 * time.Second)
			defer ticker.Stop()
			failures := 0
			for {
				select {
				case <-stopWatchdog:
					return
				case <-ticker.C:
				case <-probeTrigger:
					select {
					case <-stopWatchdog:
						return
					case <-time.After(1500 * time.Millisecond):
					}
				}

				if err := QuickCheckUpstream(up, 6*time.Second); err != nil {
					failures++
					logger.Printf("[%s] Kill Switch health-check failed (%d/2): %v", target, failures, err)
					if failures >= 2 {
						killSwitchTriggered.Store(true)
						logger.Printf("[%s] KILL SWITCH TRIGGERED: blocking bridge and stopping %s (PID %d)", target, origName, cmd.Process.Pid)
						bridge.ActivateKillSwitch()
						if !quitRunningApp(target, 4*time.Second) {
							if cmd.Process != nil {
								_ = cmd.Process.Kill()
							}
						}
						return
					}
				} else {
					if failures > 0 {
						logger.Printf("[%s] Kill Switch health-check recovered.", target)
					}
					failures = 0
				}
			}
		}()
	}

	waitErr := cmd.Wait()
	close(stopWatchdog)

	if killSwitchTriggered.Load() {
		msg := fmt.Sprintf(
			"Kill Switch сработал: прокси (%s) перестал отвечать.\n\n"+
				"%s остановлен, чтобы трафик не ушёл напрямую мимо прокси. "+
				"Проверьте прокси командой «antigravity-proxy test» и запустите %s снова.",
			up.MaskedSummary(),
			origName,
			displayName,
		)
		logger.Printf("[%s] INFO: Showing Kill Switch notification to user.", target)
		if gui {
			guiAlert(displayName+" — Kill Switch", msg, []string{"OK"}, "OK")
		} else {
			fmt.Fprintln(os.Stderr, "\n"+msg)
		}
		return 1
	}

	if waitErr != nil {
		logger.Printf("[%s] %s exited: %v", target, origName, waitErr)
	} else {
		logger.Printf("[%s] %s exited cleanly.", target, origName)
	}
	return 0
}
