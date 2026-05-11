package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/philipp/gokrazy-syswall/pkg/config"
	"github.com/philipp/gokrazy-syswall/pkg/display"
	"github.com/philipp/gokrazy-syswall/pkg/network"
	"github.com/philipp/gokrazy-syswall/pkg/system"
)

func main() {
	configPath := flag.String("config", "/etc/sys-wall.json", "path to config file for gokrazy extra file")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Try to load config from gokrazy extra file (golang config)
	_ = *configPath // TODO: parse JSON config from extra file
	cfg, err := config.Load()
	_ = cfg
	if err != nil {
		log.Printf("config: %v (using defaults)", err)
	}

	// Switch to graphics mode on /dev/tty0
	switchToGraphics()

	// Open framebuffer
	log.Printf("display: opening /dev/fb0")
	drawer, err := display.New("/dev/fb0")
	if err != nil {
		log.Fatalf("display: %v", err)
	}
	defer drawer.Close()

	// Initial render
	mode := display.DashboardMode
	render := func() {
		sys := system.Refresh()
		net := network.Refresh()
		if err := drawer.RenderPage(mode, sys, net, false); err != nil {
			log.Printf("render: %v", err)
		}
	}

	render()
	log.Printf("sys-wall running")

	// Listen for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Key handling: check for key presses from /dev/tty0
			checkInput(mode)
		case sig := <-sigCh:
			log.Printf("received %v, shutting down", sig)
			switchToText()
			return
		}
	}
}

func checkInput(mode display.RenderMode) {
	// Read a single key from stdin (if any available with non-blocking I/O)
	// For now, use a simple approach: poll the fd
	// TODO: proper key handling with termios

	// Handle tab navigation: in a real implementation, we'd read raw keys
	// For Gokrazy running without a TTY, just stick to dashboard mode
	_ = mode
}

func switchToGraphics() {
	if err := vtSetMode("/dev/tty0", KD_GRAPHICS); err != nil {
		log.Printf("vt: %v", err)
	}
}

func switchToText() {
	vtSetMode("/dev/tty0", KD_TEXT)
	// Switch back to VT1 to show text
	syscall.IoctlSetInt(0, VT_ACTIVATE, 1)
}

const (
	KDSETMODE = 0x4B3A
	KD_GRAPHICS = 1
	KD_TEXT     = 0
)

func vtSetMode(device string, mode int) error {
	f, err := os.Open(device)
	if err != nil {
		return err
	}
	defer f.Close()
	return syscall.IoctlSetInt(int(f.Fd()), KDSETMODE, mode)
}
