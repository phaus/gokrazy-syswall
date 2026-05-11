// Package console provides keyboard input reading from the Linux virtual console.
package console

import (
	"os"
	"sync"
	"time"

	"syscall"

	"github.com/philipp/gokrazy-syswall/internal/linuxvt"
)

var (
	once   sync.Once
	active int
)

// KeyEventType is a keyboard event from the VT.
type KeyEventType int

const (
	KeyNone KeyEventType = iota
	KeyTab1
	KeyTab2
	KeyTab3
	KeyTab4
)

// ReadKey polls the active VT from /dev/ttyN for key presses.
// Returns a KeyEventType and updates the active VT.
func ReadKey() (KeyEventType, error) {
	findActiveVT()
	path := devPath()

	f, err := os.Open(path)
	if err != nil {
		return KeyNone, nil
	}
	defer f.Close()

	// Non-blocking read
	buf := make([]byte, 1)
	f.SetDeadline(time.Now().Add(time.Millisecond))
	_, err = f.Read(buf)
	if err != nil {
		return KeyNone, nil
	}

	var k KeyEventType
	switch buf[0] {
	case '1':
		k = KeyTab1
	case '2':
		k = KeyTab2
	case '3':
		k = KeyTab3
	case '4':
		k = KeyTab4
	}
	return k, nil
}

func findActiveVT() {
	once.Do(func() {
		f, err := os.Open("/dev/tty0")
		if err != nil {
			active = 0
			return
		}
		defer f.Close()
		fd := int(f.Fd())
		// VT_OPENQRY — ask kernel for the first available VT
		n, _, _ := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), linuxvt.VT_OPENQRY, 0)
		active = int(n)
	})
}

func devPath() string {
	if active > 0 {
		return "/dev/tty" + string(rune('0'+active))
	}
	return "/dev/tty0"
}
