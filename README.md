# gokrazy-syswall

sys-wall dashboard for Gokrazy — a pure framebuffer TUI running directly on an ARM SBC.

Renders system metrics (CPU, memory, uptime), network information
(IP/MAC/gateway/DNS), and QR-based device registration onto `/dev/fb0` using `golang.org/x/image/draw`
and `github.com/fogleman/gg` with TrueType fonts.

## Features

- Dashboard page with CPU, memory, and network overview in side-by-side widgets
- System Info page with extended host details (hostname, kernel, processes, etc.)
- Network page with IPs, gateways, and DNS configuration
- QR code placeholder for device registration flow
- Configurable via `/etc/sys-wall/sysid.toml` (system ID, fingerprint, system URL)
- Automatic font fallback (system DejaVu → GoFont embedded TTF)
- 32-bit (BGRA) and 16-bit (BGR565) framebuffer pixel format support

## Installation on Gokrazy

```bash
go install github.com/gokrazy/cmd@latest

gokrazy install \
  -extra_files sysid.toml:/etc/sys-wall/sysid.toml \
  -http_port=80 \
  --branch feature/gokrazy-syswall-wip \
  github.com/philipp/gokrazy-syswall
```

## Requirements

- Gokrazy ARM Linux environment with `/dev/fb0`
- Go 1.25+
- CGO enabled (for `freetype` / Truetype font rendering)

## Build

```bash
# Host arch
go build ./...

# Cross-compile for gokrazy SBC
CGO_ENABLED=1 GOOS=linux GOARCH=arm GOARM=6 go build ./...
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build ./...
```
