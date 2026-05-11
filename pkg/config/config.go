package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	defaultRefreshIntervalMs = 1000
	defaultSystemUrl         = "https://debug.consolving.net/system"
)

// Config holds the application configuration.
type Config struct {
	SystemID          string
	IsFirstRun        bool
	RefreshIntervalMs uint64
	DefaultTab        string
	SystemURL         string
	fingerprint       string
	mu                sync.Mutex
}

// Load reads the configuration from the config directory.
func Load() (*Config, error) {
	c := &Config{
		RefreshIntervalMs: defaultRefreshIntervalMs,
		DefaultTab:        "system",
	}

	dir := configDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}

	// Load system_url from /etc/sys-wall/sysid.toml or user config
	c.SystemURL = loadSystemURL(dir)

	configPath := filepath.Join(dir, "config.toml")
	isFirstRun := !fileExists(configPath)

	if !isFirstRun {
		if err := c.loadFromFile(configPath); err != nil {
			return nil, fmt.Errorf("load config: %w", err)
		}
	}

	// Check fingerprint
	currentFP := computeFingerprint()
	if fingerprintChanged(c.fingerprint, currentFP) {
		if isFirstRun || c.SystemID == "" {
			c.SystemID = generateUUID()
		}
		c.IsFirstRun = isFirstRun || true
	}
	c.fingerprint = currentFP

	// Persist
	if err := c.save(configPath); err != nil {
		return nil, fmt.Errorf("save config: %w", err)
	}

	_ = isFirstRun // used for logging in main
	return c, nil
}

func configDir() string {
	home := os.Getenv("HOME")
	if home == "" {
		if uid, err := os.ReadFile("/proc/self/loginuid"); err == nil {
			if strings.TrimSpace(string(uid)) == "0" {
				home = "/root"
			} else {
				home = "/tmp/syswall-data"
			}
		} else {
			home = "/tmp/syswall-data"
		}
	}
	return filepath.Join(home, ".config", "sys-wall")
}

func (c *Config) loadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "system_id") {
			c.SystemID = extractValue(line)
		}
		if strings.HasPrefix(line, "fingerprint") {
			c.fingerprint = extractValue(line)
		}
		if strings.HasPrefix(line, "refresh_interval_ms") {
			if v, err := parseUint(extractValue(line)); err == nil && v > 0 {
				c.RefreshIntervalMs = v
			}
		}
	}
	return nil
}

func (c *Config) save(path string) error {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("system_id = %q\n", c.SystemID))
	sb.WriteString(fmt.Sprintf("fingerprint = %q\n", c.fingerprint))
	sb.WriteString(fmt.Sprintf("\n[general]\n"))
	sb.WriteString(fmt.Sprintf("refresh_interval_ms = %d\n", c.RefreshIntervalMs))
	sb.WriteString(fmt.Sprintf("default_tab = %q\n", c.DefaultTab))
	return os.WriteFile(path, []byte(sb.String()), 0644)
}

func extractValue(line string) string {
	start := strings.Index(line, "=")
	if start == -1 {
		return ""
	}
	val := strings.TrimSpace(line[start+1:])
	if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
		return val[1 : len(val)-1]
	}
	return val
}

func parseUint(s string) (uint64, error) {
	var v uint64
	_, err := fmt.Sscanf(s, "%d", &v)
	return v, err
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
