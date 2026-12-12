//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func detectAppBin(target string) string {
	home, _ := os.UserHomeDir()
	if target == TargetVSCode {
		candidates := []string{
			"/Applications/Visual Studio Code.app",
			filepath.Join(home, "Applications", "Visual Studio Code.app"),
			filepath.Join(home, "Desktop", "Visual Studio Code.app"),
		}
		for _, app := range candidates {
			// Check CFBundleExecutable first, then known binary names (Code / Electron)
			plist := filepath.Join(app, "Contents", "Info.plist")
			if out, err := exec.Command("defaults", "read", plist, "CFBundleExecutable").Output(); err == nil {
				execName := strings.TrimSpace(string(out))
				if execName != "" {
					p := filepath.Join(app, "Contents", "MacOS", execName)
					if _, err := os.Stat(p); err == nil {
						return p
					}
				}
			}
			for _, name := range []string{"Code", "Electron"} {
				p := filepath.Join(app, "Contents", "MacOS", name)
				if _, err := os.Stat(p); err == nil {
					return p
				}
			}
		}
		return ""
	}

	// Default: Antigravity
	candidates := []string{
		"/Applications/Antigravity.app",
		filepath.Join(home, "Applications", "Antigravity.app"),
		filepath.Join(home, "Desktop", "Antigravity.app"),
	}

	bestBin := ""
	bestVer := []int{-1}

	for _, app := range candidates {
		bin := filepath.Join(app, "Contents", "MacOS", "Antigravity")
		if _, err := os.Stat(bin); err != nil {
			continue
		}
		plist := filepath.Join(app, "Contents", "Info.plist")
		out, err := exec.Command("defaults", "read", plist, "CFBundleShortVersionString").Output()
		ver := []int{0}
		if err == nil {
			ver = parseVersionTuple(strings.TrimSpace(string(out)))
		}
		if compareVersion(ver, bestVer) > 0 {
			bestVer = ver
			bestBin = bin
		}
	}
	return bestBin
}

func parseVersionTuple(s string) []int {
	parts := strings.Split(s, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		if n, err := strconv.Atoi(p); err == nil {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return []int{0}
	}
	return out
}

func compareVersion(a, b []int) int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		va, vb := 0, 0
		if i < len(a) {
			va = a[i]
		}
		if i < len(b) {
			vb = b[i]
		}
		if va != vb {
			if va > vb {
				return 1
			}
			return -1
		}
	}
	return 0
}

func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil
}

func findRunningAppPIDs(target string) []int {
	out, err := exec.Command("ps", "-axo", "pid=,args=").Output()
	if err != nil {
		return nil
	}
	var pids []int
	self := os.Getpid()
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil || pid == self {
			continue
		}
		args := strings.Join(fields[1:], " ")
		if strings.Contains(args, "Helper") {
			continue
		}
		if target == TargetVSCode {
			if strings.Contains(args, "Visual Studio Code.app/Contents/MacOS/") {
				pids = append(pids, pid)
			}
		} else {
			if strings.Contains(args, "Antigravity.app/Contents/MacOS/Antigravity") {
				pids = append(pids, pid)
			}
		}
	}
	return pids
}

func appleScriptAppName(target string) string {
	if target == TargetVSCode {
		return "Visual Studio Code"
	}
	return "Antigravity"
}

func activateAppWindow(target string) {
	script := fmt.Sprintf(`tell application "%s" to activate`, appleScriptAppName(target))
	_ = exec.Command("osascript", "-e", script).Run()
}

func quitRunningApp(target string, timeout time.Duration) bool {
	script := fmt.Sprintf(`tell application "%s" to quit`, appleScriptAppName(target))
	_ = exec.Command("osascript", "-e", script).Run()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if len(findRunningAppPIDs(target)) == 0 {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
	for _, pid := range findRunningAppPIDs(target) {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if len(findRunningAppPIDs(target)) == 0 {
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return len(findRunningAppPIDs(target)) == 0
}

func escapeAppleScript(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	return s
}

func guiAlert(title, message string, buttons []string, defaultBtn string) string {
	quoted := make([]string, len(buttons))
	for i, b := range buttons {
		quoted[i] = `"` + escapeAppleScript(b) + `"`
	}
	defPart := ""
	if defaultBtn != "" {
		defPart = fmt.Sprintf(` default button "%s"`, escapeAppleScript(defaultBtn))
	}
	script := fmt.Sprintf(
		`button returned of (display dialog "%s" with title "%s" buttons {%s}%s)`,
		escapeAppleScript(message),
		escapeAppleScript(title),
		strings.Join(quoted, ", "),
		defPart,
	)
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func guiPromptProxy(defaultURL string) (string, bool) {
	script := fmt.Sprintf(
		`text returned of (display dialog "Введите адрес прокси (SOCKS5 или HTTP):\n\nПримеры:\nsocks5://login:password@1.2.3.4:62987\nhttp://login:password@1.2.3.4:8080" default answer "%s" with title "Настройка прокси" buttons {"Отмена", "Сохранить"} default button "Сохранить")`,
		escapeAppleScript(defaultURL),
	)
	out, err := exec.Command("osascript", "-e", script).Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(out)), true
}

func platformUninstallPaths() []string {
	home, _ := os.UserHomeDir()
	return []string{
		"/Applications/Antigravity 2.0.app",
		filepath.Join(home, "Applications", "Antigravity 2.0.app"),
		filepath.Join(home, "Desktop", "Antigravity 2.0.app"),
		"/Applications/VS Code 2.0.app",
		filepath.Join(home, "Applications", "VS Code 2.0.app"),
		filepath.Join(home, "Desktop", "VS Code 2.0.app"),
		"/Applications/Antigravity Proxy.app",
		filepath.Join(home, "Applications", "Antigravity Proxy.app"),
		filepath.Join(home, ".local", "bin", "antigravity-proxy"),
		filepath.Join(home, ".local", "share", "antigravity-proxy"),
	}
}
