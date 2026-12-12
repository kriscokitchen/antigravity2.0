package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const (
	AppVersion        = "2.1.0"
	NoProxyValue      = "localhost,127.0.0.1,::1,.local"
	ChromiumBypass    = "localhost;127.0.0.1;[::1];<local>"
	ChromiumHostRules = "MAP * ~NOTFOUND , EXCLUDE 127.0.0.1 , EXCLUDE localhost , EXCLUDE ::1"
)

type Config struct {
	ProxyURL   string `json:"proxy_url"`
	AppBin     string `json:"app_bin"`
	KillSwitch *bool  `json:"kill_switch,omitempty"`
	UpdatedAt  int64  `json:"updated_at"`
}

func (c *Config) KillSwitchEnabled() bool {
	if c == nil || c.KillSwitch == nil {
		return true // enabled by default (fail-closed)
	}
	return *c.KillSwitch
}

type State struct {
	LauncherPID int    `json:"launcher_pid"`
	AppPID      int    `json:"app_pid"`
	BridgePort  int    `json:"bridge_port"`
	Upstream    string `json:"upstream"`
	KillSwitch  bool   `json:"kill_switch"`
	StartedAt   int64  `json:"started_at"`
}

func configDir() string {
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, "antigravity-proxy")
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "antigravity-proxy")
}

func configFile() string { return filepath.Join(configDir(), "config.json") }
func stateFile() string  { return filepath.Join(configDir(), "state.json") }
func logFile() string    { return filepath.Join(configDir(), "launcher.log") }

func ensureConfigDir() error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(dir, 0o700)
	}
	return nil
}

func initLogger() (*log.Logger, *os.File) {
	_ = ensureConfigDir()
	f, err := os.OpenFile(logFile(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return log.New(os.Stderr, "", log.LstdFlags), nil
	}
	return log.New(f, "", log.LstdFlags), f
}

func loadConfig() (*Config, error) {
	data, err := os.ReadFile(configFile())
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func saveConfig(proxyURL, appBin string) error {
	if _, err := ParseUpstreamProxy(proxyURL); err != nil {
		return err
	}
	if err := ensureConfigDir(); err != nil {
		return err
	}
	if appBin == "" {
		appBin = detectAntigravityBin()
	}
	ks := true
	if prev, err := loadConfig(); err == nil && prev != nil && prev.KillSwitch != nil {
		ks = *prev.KillSwitch
	}
	cfg := Config{
		ProxyURL:   proxyURL,
		AppBin:     appBin,
		KillSwitch: &ks,
		UpdatedAt:  time.Now().Unix(),
	}
	return writeConfigStruct(&cfg)
}

func setKillSwitch(enabled bool) error {
	cfg, err := loadConfig()
	if err != nil || cfg == nil {
		return fmt.Errorf("конфиг не найден — сначала выполните: antigravity-proxy config")
	}
	cfg.KillSwitch = &enabled
	cfg.UpdatedAt = time.Now().Unix()
	return writeConfigStruct(cfg)
}

func writeConfigStruct(cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := configFile() + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, configFile()); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(configFile(), 0o600)
	}
	return nil
}

func loadState() (*State, error) {
	data, err := os.ReadFile(stateFile())
	if err != nil {
		return nil, err
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func saveState(st *State) {
	_ = ensureConfigDir()
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(stateFile(), data, 0o600)
}

func clearState() {
	_ = os.Remove(stateFile())
}

func checkConflictingVSCodeProxy() string {
	home, _ := os.UserHomeDir()
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			filepath.Join(home, "Library", "Application Support", "Antigravity", "User", "settings.json"),
			filepath.Join(home, ".config", "Antigravity", "User", "settings.json"),
		}
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			candidates = []string{
				filepath.Join(appData, "Antigravity", "User", "settings.json"),
			}
		}
	default:
		candidates = []string{
			filepath.Join(home, ".config", "Antigravity", "User", "settings.json"),
		}
	}
	for _, p := range candidates {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var m map[string]any
		if json.Unmarshal(raw, &m) == nil {
			if v, ok := m["http.proxy"].(string); ok && v != "" {
				return fmt.Sprintf("%s (http.proxy = %s)", p, v)
			}
		}
	}
	return ""
}
