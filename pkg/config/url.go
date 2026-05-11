package config

import (
	"os"
	"path/filepath"
	"strings"
)

func loadSystemURL(configDir string) string {
	url := defaultSystemUrl

	// Check /etc/sys-wall/sysid.toml first (system-level)
	etcPath := "/etc/sys-wall/sysid.toml"
	if data, err := os.ReadFile(etcPath); err == nil {
		if v := parseTomlString(data, "system_url"); v != "" {
			url = v
		}
	}

	// User config dir
	userPath := filepath.Join(configDir, "sysid.toml")
	if data, err := os.ReadFile(userPath); err == nil {
		if v := parseTomlString(data, "system_url"); v != "" {
			url = v
		}
	}

	// Persist the URL to user config
	_ = saveSystemURL(userPath, url)

	// Env override
	if env := os.Getenv("SYSWALL_SYSTEM_URL"); env != "" {
		url = env
	}

	return url
}

func parseTomlString(data []byte, key string) string {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, key+" =") || strings.HasPrefix(line, key+"=") {
			return extractValue(line)
		}
	}
	return ""
}

func saveSystemURL(path string, url string) error {
	var sb strings.Builder
	sb.WriteString("system_url = ")
	sb.WriteString("\"")
	sb.WriteString(url)
	sb.WriteString("\"\n")
	return os.WriteFile(path, []byte(sb.String()), 0644)
}
