//go:build windows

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
	"unsafe"
)

var (
	user32          = syscall.NewLazyDLL("user32.dll")
	procMessageBoxW = user32.NewProc("MessageBoxW")
)

const (
	mbOK              = 0x00000000
	mbYesNo           = 0x00000004
	mbYesNoCancel     = 0x00000003
	mbIconInformation = 0x00000040
	mbIconWarning     = 0x00000030
	idYes             = 6
	idNo              = 7
	idCancel          = 2
)

func detectAppBin(target string) string {
	localAppData := os.Getenv("LOCALAPPDATA")
	programFiles := os.Getenv("ProgramFiles")
	var candidates []string
	if target == TargetVSCode {
		candidates = []string{
			filepath.Join(localAppData, "Programs", "Microsoft VS Code", "Code.exe"),
			filepath.Join(programFiles, "Microsoft VS Code", "Code.exe"),
		}
	} else {
		candidates = []string{
			filepath.Join(localAppData, "Programs", "Antigravity", "Antigravity.exe"),
			filepath.Join(localAppData, "Programs", "Antigravity IDE", "Antigravity IDE.exe"),
			filepath.Join(localAppData, "Antigravity", "Antigravity.exe"),
			filepath.Join(programFiles, "Antigravity", "Antigravity.exe"),
		}
	}
	for _, p := range candidates {
		if p != "" {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

func windowsImageName(target string) string {
	if target == TargetVSCode {
		return "Code.exe"
	}
	return "Antigravity.exe"
}

func windowsProcessName(target string) string {
	if target == TargetVSCode {
		return "Code"
	}
	return "Antigravity"
}

func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	const processQueryLimitedInfo = 0x1000
	h, err := syscall.OpenProcess(processQueryLimitedInfo, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var code uint32
	if err := syscall.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code == 259 // STILL_ACTIVE
}

func findRunningAppPIDs(target string) []int {
	img := windowsImageName(target)
	cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq "+img, "/FO", "CSV", "/NH")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var pids []int
	self := os.Getpid()
	prefix := `"` + img + `"`
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(strings.ToLower(line), strings.ToLower(prefix)) {
			continue
		}
		parts := strings.Split(line, `","`)
		if len(parts) >= 2 {
			pidStr := strings.Trim(parts[1], `"`)
			if pid, err := strconv.Atoi(pidStr); err == nil && pid != self {
				pids = append(pids, pid)
			}
		}
	}
	return pids
}

func activateAppWindow(target string) {
	ps := fmt.Sprintf(
		`Add-Type -Name W -Namespace N -MemberDefinition '[DllImport("user32.dll")]public static extern bool SetForegroundWindow(IntPtr h);'; $p=Get-Process %s -ErrorAction SilentlyContinue | Where-Object {$_.MainWindowHandle -ne 0} | Select-Object -First 1; if($p){[N.W]::SetForegroundWindow($p.MainWindowHandle)}`,
		windowsProcessName(target),
	)
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
}

func quitRunningApp(target string, timeout time.Duration) bool {
	img := windowsImageName(target)
	cmd := exec.Command("taskkill", "/IM", img)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if len(findRunningAppPIDs(target)) == 0 {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
	force := exec.Command("taskkill", "/F", "/IM", img)
	force.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = force.Run()
	time.Sleep(500 * time.Millisecond)
	return len(findRunningAppPIDs(target)) == 0
}

func messageBox(title, message string, flags uintptr) int {
	tPtr, _ := syscall.UTF16PtrFromString(title)
	mPtr, _ := syscall.UTF16PtrFromString(message)
	ret, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(tPtr)), flags)
	return int(ret)
}

func guiAlert(title, message string, buttons []string, defaultBtn string) string {
	switch len(buttons) {
	case 1:
		messageBox(title, message, mbOK|mbIconInformation)
		return buttons[0]
	case 2:
		ret := messageBox(title, message, mbYesNo|mbIconWarning)
		if ret == idYes {
			return buttons[1]
		}
		return buttons[0]
	default:
		msg := fmt.Sprintf("%s\n\nДа — %s\nНет — %s\nОтмена — %s", message, buttons[1], buttons[2], buttons[0])
		ret := messageBox(title, msg, mbYesNoCancel|mbIconWarning)
		switch ret {
		case idYes:
			return buttons[1]
		case idNo:
			return buttons[2]
		default:
			return buttons[0]
		}
	}
}

func guiPromptProxy(defaultURL string) (string, bool) {
	esc := strings.ReplaceAll(defaultURL, "'", "''")
	ps := fmt.Sprintf(
		`Add-Type -AssemblyName Microsoft.VisualBasic; $v = [Microsoft.VisualBasic.Interaction]::InputBox('Введите адрес прокси (SOCKS5 или HTTP):' + [Environment]::NewLine + 'socks5://login:password@1.2.3.4:62987', 'Настройка прокси', '%s'); Write-Output $v`,
		esc,
	)
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	res := strings.TrimSpace(string(out))
	if res == "" {
		return "", false
	}
	return res, true
}

func platformUninstallPaths() []string {
	localAppData := os.Getenv("LOCALAPPDATA")
	appData := os.Getenv("APPDATA")
	userProfile := os.Getenv("USERPROFILE")
	return []string{
		filepath.Join(localAppData, "antigravity-proxy"),
		filepath.Join(userProfile, "Desktop", "Antigravity 2.0.lnk"),
		filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Antigravity 2.0.lnk"),
		filepath.Join(userProfile, "Desktop", "VS Code 2.0.lnk"),
		filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "VS Code 2.0.lnk"),
	}
}
