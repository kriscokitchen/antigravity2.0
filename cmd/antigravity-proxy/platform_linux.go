//go:build linux

package main

import (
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
		if p, err := exec.LookPath("code"); err == nil {
			return p
		}
		for _, p := range []string{"/usr/share/code/code", "/usr/bin/code", "/opt/visual-studio-code/code", "/snap/bin/code"} {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
		return ""
	}

	if p, err := exec.LookPath("antigravity"); err == nil {
		return p
	}
	for _, p := range []string{"/opt/Antigravity/antigravity", "/opt/antigravity/antigravity", "/usr/bin/antigravity", "/usr/share/antigravity/antigravity"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	matches, _ := filepath.Glob(filepath.Join(home, "Applications", "*Antigravity*.AppImage"))
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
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
		lower := strings.ToLower(args)
		if strings.Contains(lower, "antigravity-proxy") || strings.Contains(lower, "--type=") {
			continue
		}
		if target == TargetVSCode {
			if strings.Contains(lower, "/code/code") || strings.HasSuffix(fields[1], "/code") {
				pids = append(pids, pid)
			}
		} else {
			if strings.Contains(lower, "antigravity") && !strings.Contains(lower, "language_server") {
				pids = append(pids, pid)
			}
		}
	}
	return pids
}

func activateAppWindow(target string) {
	if _, err := exec.LookPath("wmctrl"); err == nil {
		name := "Antigravity"
		if target == TargetVSCode {
			name = "Visual Studio Code"
		}
		_ = exec.Command("wmctrl", "-a", name).Run()
	}
}

func quitRunningApp(target string, timeout time.Duration) bool {
	for _, pid := range findRunningAppPIDs(target) {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if len(findRunningAppPIDs(target)) == 0 {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
	return len(findRunningAppPIDs(target)) == 0
}

func guiAlert(title, message string, buttons []string, defaultBtn string) string {
	if _, err := exec.LookPath("zenity"); err == nil {
		if len(buttons) == 1 {
			_ = exec.Command("zenity", "--info", "--title="+title, "--text="+message).Run()
			return buttons[0]
		}
		err := exec.Command("zenity", "--question", "--title="+title, "--text="+message,
			"--ok-label="+buttons[1], "--cancel-label="+buttons[0]).Run()
		if err == nil {
			return buttons[1]
		}
		return buttons[0]
	}
	return defaultBtn
}

func guiPromptProxy(defaultURL string) (string, bool) {
	if _, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command("zenity", "--entry",
			"--title=Настройка прокси",
			"--text=Введите адрес прокси (socks5://login:pass@ip:port или http://...):",
			"--entry-text="+defaultURL).Output()
		if err == nil {
			return strings.TrimSpace(string(out)), true
		}
	}
	return "", false
}

func platformUninstallPaths() []string {
	home, _ := os.UserHomeDir()
	return []string{
		filepath.Join(home, ".local", "share", "applications", "antigravity-2-0.desktop"),
		filepath.Join(home, ".local", "share", "applications", "vs-code-2-0.desktop"),
		filepath.Join(home, ".local", "bin", "antigravity-proxy"),
		filepath.Join(home, ".local", "share", "antigravity-proxy"),
	}
}
