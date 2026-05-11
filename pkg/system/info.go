package system

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

// Info holds system-wide information.
type Info struct {
	Hostname        string
	Uptime          time.Duration
	ProcessCount    int
	CPUUsage        float64
	CPUCores        int
	MemoryUsed      uint64
	MemoryTotal     uint64
	MemoryPercent   float64
	KernelVersion   string
	OSName          string
	OSVersion       string
	OSCodename      string
}

// Refresh updates the system info.
func Refresh() *Info {
	cpuBefore := readCPUTime()
	time.Sleep(100 * time.Millisecond)
	cpuAfter := readCPUTime()

	return &Info{
		Hostname:      getHostname(),
		Uptime:        readUptime(),
		ProcessCount:  countProcesses(),
		CPUUsage:      calcCPU(cpuBefore, cpuAfter),
		CPUCores:      coresPerCgroup(),
		MemoryTotal:   memTotal(),
		MemoryUsed:    memUsed(),
		MemoryPercent: memPercent(),
		KernelVersion: readKernelVersion(),
		OSName:        osField("NAME"),
		OSVersion:     osField("VERSION"),
		OSCodename:    osField("VERSION_CODENAME"),
	}
}

func readUptime() time.Duration {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	sep := strings.Fields(string(data))
	if len(sep) < 1 {
		return 0
	}
	secs, _ := strconv.ParseFloat(sep[0], 64)
	return time.Duration(secs * float64(time.Second))
}

func getHostname() string {
	if data, err := os.ReadFile("/etc/hostname"); err == nil {
		return strings.TrimSpace(string(data))
	}
	n, _ := os.Hostname()
	return n
}

func countProcesses() int {
	count := 0
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0
	}
	for _, e := range entries {
		if e.IsDir() {
			if _, err := strconv.Atoi(e.Name()); err == nil {
				count++
			}
		}
	}
	return count
}

type cpuTime struct {
	user, nice, system, idle, iowait, irq, softirq, steal float64
}

func readCPUTime() cpuTime {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuTime{}
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		if fields := strings.Fields(sc.Text()); len(fields) >= 8 && fields[0] == "cpu" {
			var v float64
			var c cpuTime
			for i := 1; i < 8; i++ {
				v, _ = strconv.ParseFloat(fields[i], 64)
				switch i {
				case 1:
					c.user = v
				case 2:
					c.nice = v
				case 3:
					c.system = v
				case 4:
					c.idle = v
				case 5:
					c.iowait = v
				case 6:
					c.irq = v
				case 7:
					c.softirq = v
				}
			}
			return c
		}
	}
	return cpuTime{}
}

func calcCPU(before, after cpuTime) float64 {
	bIdle := before.idle + before.iowait
	aIdle := after.idle + after.iowait
	bTotal := before.user + before.nice + before.system + before.idle + before.iowait + before.irq + before.softirq + before.steal
	aTotal := after.user + after.nice + after.system + after.idle + after.iowait + after.irq + after.softirq + after.steal
	dIdle := aIdle - bIdle
	dTotal := aTotal - bTotal
	if dTotal == 0 {
		return 0
	}
	return (1 - dIdle/dTotal) * 100
}

func coresPerCgroup() int {
	data, err := os.ReadFile("/sys/fs/cgroup/cpu/stats")
	if err == nil {
		sc := bufio.NewScanner(strings.NewReader(string(data)))
		for sc.Scan() {
			if strings.Contains(sc.Text(), "nr_running") {
				// skip
			}
		}
	}
	// Fallback: count cpuN directories
	entries, err := os.ReadDir("/sys/devices/system/cpu")
	if err != nil {
		return 1
	}
	count := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "cpu") {
			count++
		}
	}
	if count == 0 {
		return 1
	}
	return count
}

func memTotal() uint64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 && fields[0] == "MemTotal:" {
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			return v * 1024
		}
	}
	return 0
}

func memFree() uint64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 && fields[0] == "MemFree:" {
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			return v * 1024
		}
	}
	return 0
}

func memAvailable() uint64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 && fields[0] == "MemAvailable:" {
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			return v * 1024
		}
	}
	return 0
}

func memUsed() uint64 {
	total := memTotal()
	available := memAvailable()
	if available > 0 {
		if total > available {
			return total - available
		}
		return total
	}
	free := memFree()
	c := cached()
	return total - free - c
}

func cached() uint64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 {
			switch {
			case fields[0] == "Cached:":
				v, _ := strconv.ParseUint(fields[1], 10, 64)
				return v * 1024
			case fields[0] == "Shmem:":
				v, _ := strconv.ParseUint(fields[1], 10, 64)
				return v * 1024
			}
		}
	}
	return 0
}

func memPercent() float64 {
	total := memTotal()
	used := memUsed()
	if total == 0 {
		return 0
	}
	return float64(used) / float64(total) * 100
}

func readKernelVersion() string {
	out, err := os.ReadFile("/proc/version")
	if err == nil {
		fields := strings.Fields(string(out))
		for i, f := range fields {
			if f == "Linux" && i+1 < len(fields) {
				return "Linux " + fields[i+1]
			}
		}
	}
	return "unknown"
}

func osField(key string) string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return ""
	}
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	prefix := key + "="
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, prefix) {
			return strings.Trim(line[len(prefix):], "\"")
		}
	}
	return ""
}

// FormatDuration formats time.Duration as "Xd Xh Xm".
func FormatDuration(d time.Duration) string {
	secs := uint64(d.Seconds())
	return strconv.FormatUint(secs/86400, 10) + "d " +
		strconv.FormatUint((secs%86400)/3600, 10) + "h " +
		strconv.FormatUint((secs%3600)/60, 10) + "m"
}

// FormatMemory formats bytes as "X MB".
func FormatMemory(bytes uint64) string {
	mb := float64(bytes) / 1048576.0
	return strconv.FormatFloat(mb, 'f', 0, 64) + " MB"
}

// FormatMemoryPrecise formats bytes as "X.X GB" or "X MB" depending on size.
func FormatMemoryPrecise(bytes uint64) string {
	fb := float64(bytes)
	if fb >= 1073741824 {
		return strconv.FormatFloat(fb/1073741824, 'f', 1, 64) + " GB"
	}
	return strconv.FormatFloat(fb/1048576, 'f', 0, 64) + " MB"
}

// GetTTYPath detects the TTY device.
func GetTTYPath() string {
	// Method 1: /proc/self/stat field 7 (tty_nr)
	if data, err := os.ReadFile("/proc/self/stat"); err == nil {
		closeParen := strings.Index(string(data), ")")
		if closeParen > 0 {
			fields := strings.Fields(string(data)[closeParen+1:])
			if len(fields) > 0 {
				if ttyNr, err := strconv.ParseInt(fields[0], 10, 64); err == nil && ttyNr > 0 {
					minor := ttyNr % 256
					if minor >= 1 && minor <= 63 {
						return "/dev/tty" + strconv.FormatUint(uint64(minor), 10)
					}
				}
			}
		}
	}
	// Method 2: systemd service file
	for _, p := range []string{"/etc/systemd/system/sys-wall.service", "/lib/systemd/system/sys-wall.service"} {
		if data, err := os.ReadFile(p); err == nil {
			sc := bufio.NewScanner(strings.NewReader(string(data)))
			for sc.Scan() {
				if strings.HasPrefix(sc.Text(), "TTYPath=") {
					return strings.TrimSpace(sc.Text()[8:])
				}
			}
		}
	}
	// Method 3: /proc/self/fd/0
	if link, err := os.Readlink("/proc/self/fd/0"); err == nil {
		if strings.HasPrefix(link, "/dev/pts/") {
			return link
		}
	}
	return "/dev/tty1"
}

// DetectConsolePath returns the path to the console device for graphics mode.
func DetectConsolePath() string {
	// Try /dev/tty1 as default graphics console
	return "/dev/tty1"
}

// GetSyswallConfigDir returns the config directory path.
func GetSyswallConfigDir() string {
	home, _ := os.UserHomeDir()
	if home == "" {
		if uid, err := os.ReadFile("/proc/self/loginuid"); err == nil {
			if strings.TrimSpace(string(uid)) == "0" {
				return "/root/.config/sys-wall"
			}
		}
		return "/tmp/syswall-data"
	}
	// Check if running as root with HOME set
	if os.Geteuid() == 0 {
		home = "/root"
	}
	return strings.Join([]string{home, ".config", "sys-wall"}, "/")
}
