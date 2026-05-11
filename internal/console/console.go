package console

// LeaseForGraphics switches to graphics mode on the console.
func LeaseForGraphics() {
	// On Gokrazy, we switch to graphics via /dev/tty0 ioctl
	// The main.go handles VT mode switching
}

// CleanupGraphics switches back to text mode.
func CleanupGraphics() {
	// Placeholder — VT mode switching handled in main.go
}
