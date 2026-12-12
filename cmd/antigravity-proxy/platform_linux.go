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

func detectAntigravityBin() string {
	if p, err := exec.LookPath("antigravity"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		"/opt/Antigravity/antigravity",
		"/opt/antigravity/antigravity",
		"/usr/bin/antigravity",
		"/usr/share/antigravity/antigravity",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	// Check AppImages in ~/Applications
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

func findRunningAntigravityPIDs() []int {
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
		if strings.Contains(lower, "antigravity") &&
			!strings.Contains(lower, "antigravity-proxy") &&
			!strings.Contains(lower, "--type=") &&
			!strings.Contains(lower, "language_server") {
			pids = append(pids, pid)
		}
	}
	return pids
}

func activateAntigravityWindow() {
	if _, err := exec.LookPath("wmctrl"); err == nil {
		_ = exec.Command("wmctrl", "-a", "Antigravity").Run()
	}
}

func quitRunningAntigravity(timeout time.Duration) bool {
	for _, pid := range findRunningAntigravityPIDs() {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if len(findRunningAntigravityPIDs()) == 0 {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
	return len(findRunningAntigravityPIDs()) == 0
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
			"--title=Antigravity 2.0 — Настройка",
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
		filepath.Join(home, ".local", "bin", "antigravity-proxy"),
		filepath.Join(home, ".local", "share", "antigravity-proxy"),
	}
}
