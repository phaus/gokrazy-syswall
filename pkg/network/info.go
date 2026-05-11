package network

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
)

// Info holds network state information.
type Info struct {
	IPAddresses  []string
	PrimaryMAC   string
	IPv4Gateway  string
	IPv6Gateway  string
	DNSServers   []string
}

// Refresh collects the current network state.
func Refresh() *Info {
	return &Info{
		IPAddresses:  collectIPs(),
		PrimaryMAC:   collectMAC(),
		IPv4Gateway:  collectGateway("4"),
		IPv6Gateway:  collectGateway("6"),
		DNSServers:   collectDNS(),
	}
}

func collectIPs() []string {
	ips := ipsFromHostname()
	if len(ips) > 0 {
		return ips
	}
	return ipsFromIpCmd()
}

func ipsFromHostname() []string {
	out, err := exec.Command("hostname", "-I").Output()
	if err != nil {
		return nil
	}
	var ips []string
	for _, ip := range strings.Fields(string(out)) {
		ip = strings.TrimSpace(ip)
		if ip != "" && !strings.HasPrefix(ip, "127.") {
			ips = append(ips, ip)
		}
	}
	return ips
}

func ipsFromIpCmd() []string {
	out, err := exec.Command("ip", "-o", "-4", "addr", "show").Output()
	if err != nil {
		return nil
	}
	var ips []string
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		line := sc.Text()
		// find "inet " and extract the IP before "/"
		if idx := strings.Index(line, "inet "); idx >= 0 {
			rest := line[idx+5:]
			ip := strings.SplitN(rest, "/", 2)[0]
			ip = strings.TrimSpace(ip)
			if ip != "" && !strings.HasPrefix(ip, "127.") {
				ips = append(ips, ip)
			}
		}
	}
	return ips
}

func collectMAC() string {
	dir, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return "n/a"
	}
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
	return "n/a"
}

func collectGateway(family string) string {
	out, err := exec.Command("ip", "-"+family, "route", "list", "default").Output()
	if err != nil {
		return ""
	}
	line := string(out)
	if strings.Index(line, "via ") < 0 {
		return ""
	}
	gw := strings.Fields(line[strings.Index(line, "via ")+4:])[0]
	return gw
}

func collectDNS() []string {
	var servers []string

	// Parse /etc/resolv.conf
	func() {
		func() {
			var fpath string
			if info, err := os.Lstat("/etc/resolv.conf"); err == nil && info.Mode()&os.ModeSymlink != 0 {
				target, err := os.Readlink("/etc/resolv.conf")
				if err == nil && strings.HasSuffix(target, "run/systemd/resolve/resolv.conf") {
					fpath = "/run/systemd/resolve/resolv.conf"
				} else {
					fpath = "/etc/resolv.conf"
				}
			} else {
				fpath = "/etc/resolv.conf"
			}
			data, err := os.ReadFile(fpath)
			if err != nil {
				return
			}
			sc := bufio.NewScanner(strings.NewReader(string(data)))
			for sc.Scan() {
				if strings.HasPrefix(sc.Text(), "nameserver ") {
					fields := strings.Fields(sc.Text())
					if len(fields) >= 2 {
						servers = append(servers, fields[1])
					}
				}
			}
		}()

		// Also check systemd-resolved stub if resolv.conf points there
		if _, err := os.Lstat("/etc/resolv.conf"); err == nil {
			target, _ := os.Readlink("/etc/resolv.conf")
			if strings.HasSuffix(target, "run/systemd/resolve/resolv.conf") {
				data, err := os.ReadFile("/run/systemd/resolve/resolv.conf")
				if err == nil {
					sc := bufio.NewScanner(strings.NewReader(string(data)))
					for sc.Scan() {
						line := strings.TrimSpace(sc.Text())
						if strings.HasPrefix(line, "DNS=") {
							for _, s := range strings.Fields(line[4:]) {
								found := false
								for _, existing := range servers {
									if existing == s {
										found = true
										break
									}
								}
								if !found && s != "" {
									servers = append(servers, s)
								}
							}
						}
					}
				}
			}
		}
	}()

	return servers
}
