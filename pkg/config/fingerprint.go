package config

import (
	"os"
	"os/exec"
	"strings"
)

func computeFingerprint() string {
	hostname := getHostname()
	mac := getPrimaryMAC()
	kernel := getKernelVersion()
	return hostname + "|" + mac + "|" + kernel
}

func getHostname() string {
	if data, err := os.ReadFile("/etc/hostname"); err == nil {
		if s := strings.TrimSpace(string(data)); s != "" {
			return s
		}
	}
	out, err := exec.Command("hostname").Output()
	if err == nil {
		return strings.TrimSpace(string(out))
	}
	return "unknown"
}

func getPrimaryMAC() string {
	dir, err := os.ReadDir("/sys/class/net")
	if err == nil {
		for _, e := range dir {
			if e.Name() == "lo" {
				continue
			}
			data, err := os.ReadFile("/sys/class/net/" + e.Name() + "/address")
			if err == nil {
				mac := strings.TrimSpace(string(data))
				if mac != "" && mac != "00:00:00:00:00:00" {
					return mac
				}
			}
		}
	}
	return ""
}

func getKernelVersion() string {
	out, err := exec.Command("uname", "-r").Output()
	if err == nil {
		return strings.TrimSpace(string(out))
	}
	if data, err := os.ReadFile("/proc/version"); err == nil {
		for _, word := range strings.Fields(string(data)) {
			if strings.HasPrefix(word, "Linux") {
				if !strings.HasPrefix(word, "Linux ") {
					return "Linux" + word[5:]
				}
				return "Linux"
			}
		}
	}
	return "unknown"
}

func fingerprintChanged(stored, current string) bool {
	return stored != current
}

func generateUUID() string {
	return newUUIDv4()
}
