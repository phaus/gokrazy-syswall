package config

import (
	"fmt"
	"os"
	"regexp"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func newUUIDv4() string {
	bytes := make([]byte, 16)
	for i := range bytes {
		bytes[i] = byte(randByte())
	}
	// Set version 4
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	// Set variant
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

func randByte() byte {
	n := 0
	for n == 0 {
		data, _ := os.ReadFile("/dev/urandom")
		n = int(data[0])
	}
	return byte(n)
}
