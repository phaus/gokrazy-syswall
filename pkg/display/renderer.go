package display

import (
	"image"
	"image/color"
	"math"
	"os"
	"strconv"

	"github.com/philipp/gokrazy-syswall/pkg/config"
	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
	gofont "golang.org/x/image/font/gofont/goregular"

	"github.com/philipp/gokrazy-syswall/internal/fb"
	"github.com/philipp/gokrazy-syswall/pkg/network"
	"github.com/philipp/gokrazy-syswall/pkg/system"
)

// RenderMode defines what page to render.
type RenderMode int

const (
	DashboardMode RenderMode = iota
	SystemPage
	NetworkPage
	RegisterPage
)

// Drawer renders sys-wall content to the Linux framebuffer.
type Drawer struct {
	fbDev       *fb.Device
	vinfo       fb.VarScreeninfo
	dc          *gg.Context
	buffer      *image.RGBA
	config      *config.Config
	width       int
	height      int
	scale       float64
	registered  bool
}

// New creates a Drawer backed by /dev/fb0.
func New(fbPath string, cfg *config.Config) (*Drawer, error) {
	if cfg == nil {
		cfg = &config.Config{}
	}
	dev, err := fb.Open(fbPath)
	if err != nil {
		return nil, err
	}
	vinfo, err := dev.VarScreeninfo()
	if err != nil {
		dev.Close()
		return nil, err
	}

	w := int(vinfo.Xres)
	h := int(vinfo.Yres)
	scale := math.Max(1.0, float64(w)/1024.0)

	dc := gg.NewContext(w, h)
	buffer := image.NewRGBA(image.Rect(0, 0, w, h))

	font := loadFont()
	size := 14 * scale
	face := truetype.NewFace(font, &truetype.Options{Size: size, DPI: 96})
	if face != nil {
		dc.SetFontFace(face)
	}

	return &Drawer{
		fbDev:      dev,
		vinfo:      vinfo,
		dc:         dc,
		buffer:     buffer,
		config:     cfg,
		width:      w,
		height:     h,
		scale:      scale,
		registered: cfg.SystemID != "",
	}, nil
}

func loadFont() *truetype.Font {
	for _, path := range []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
		"/usr/share/fonts/TTF/DejaVuSansMono.ttf",
		"/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
	} {
		data, err := os.ReadFile(path)
		if err == nil {
			if f, err := truetype.Parse(data); err == nil {
				return f
			}
		}
	}
	if f, err := truetype.Parse(gofont.TTF); err == nil {
		return f
	}
	return nil
}

// Close releases the framebuffer.
func (d *Drawer) Close() {
	d.fbDev.Close()
}

// RenderPage renders the current page to the framebuffer.
func (d *Drawer) RenderPage(mode RenderMode, sys *system.Info, net *network.Info) error {
	dc := d.dc
	sc := d.scale

	dc.Clear()

	switch mode {
	case DashboardMode:
		d.renderDashboard(dc, sys, net, sc)
	case SystemPage:
		d.renderSystemPage(dc, sys, net, sc)
	case NetworkPage:
		d.renderNetworkPage(dc, net, sc)
	case RegisterPage:
		d.renderRegisterPage(dc, d.registered, sc)
	}

	return d.blit()
}

func (d *Drawer) renderDashboard(dc *gg.Context, sys *system.Info, net *network.Info, sc float64) {
	em := sc * 14

	// Title
	dc.SetRGBA255(51, 153, 128, 255)
	dc.DrawStringAnchored("sys-wall", float64(d.width)/2, em, 0.5, 0)

	// System widget
	drawBox(dc, 10, em*4, float64(d.width/2-15), float64(d.height)-em*5, color.RGBA{20, 30, 20, 255}, color.RGBA{180, 180, 0, 255})
	drawTitleRow(dc, "System Info", float64(d.width/4), em*4+12)
	drawSystemLabel(dc, "Host", sys.Hostname, float64(d.width/4), em*5)
	drawSystemLabel(dc, "CPU", formatCPURow(sys.CPUUsage, sys.CPUCores), float64(d.width/4), em*5+em*1.5)
	drawSystemLabel(dc, "Mem", formatMemPct(sys.MemoryUsed, sys.MemoryTotal), float64(d.width/4), em*5+em*3.0)
	drawSystemLabel(dc, "OS", joinStrings(sys.OSName, sys.OSVersion), float64(d.width/4), em*5+em*4.5)
	drawSystemLabel(dc, "Kernel", sys.KernelVersion, float64(d.width/4), em*5+em*6.0)
	drawSystemLabel(dc, "Uptime", system.FormatDuration(sys.Uptime), float64(d.width/4), em*5+em*7.5)
	drawSystemLabel(dc, "Procs", strconv.Itoa(sys.ProcessCount), float64(d.width/4), em*5+em*9.0)

	// Network widget
	nw := float64(d.width/2 + 15)
	drawBox(dc, nw, em*4, float64(d.width/2-15), float64(d.height)-em*5, color.RGBA{30, 20, 30, 255}, color.RGBA{180, 0, 180, 255})
	drawTitleRow(dc, "Network", nw+float64(d.width/4), em*4+12)

	// Network labels
	drawNetLabel(dc, "MAC", net.PrimaryMAC, nw+float64(d.width/4), em*5)
	drawNetLabel(dc, "v4gw", net.IPv4Gateway, nw+float64(d.width/4), em*5+em*1.5)
	drawNetLabel(dc, "v6gw", net.IPv6Gateway, nw+float64(d.width/4), em*5+em*3.0)

	for i, ip := range net.IPAddresses {
		drawNetLabel(dc, "IP", ip, nw+float64(d.width/4), em*5+em*(4.5+float64(i)*1.5))
	}
	for i, dns := range net.DNSServers {
		drawNetLabel(dc, "DNS", dns, nw+float64(d.width/4), em*5+em*(float64(len(net.IPAddresses)+8+i)*1.5))
	}

	drawTabBar(dc, DashboardMode, em, float64(d.height)-em)
}

func (d *Drawer) renderSystemPage(dc *gg.Context, sys *system.Info, net *network.Info, sc float64) {
	em := sc * 14
	dc.SetRGBA255(51, 153, 128, 255)
	dc.DrawStringAnchored("System Info", float64(d.width)/2, em, 0.5, 0)

	sw := float64(d.width/2) - 10
	drawBox(dc, 10, em*3.5, sw, float64(d.height)-em*4, color.RGBA{20, 30, 20, 255}, color.RGBA{180, 180, 0, 255})
	drawTitleRow(dc, "System Info", float64(d.width/4), em*3.5+12)

	y := em * 4.5
	drawLabelRow(dc, "Hostname", sys.Hostname, float64(d.width/4), y)
	drawLabelRow(dc, "Uptime", system.FormatDuration(sys.Uptime), float64(d.width/4), y+em*1.5)
	drawLabelRow(dc, "OS", joinStrings(sys.OSName, sys.OSVersion), float64(d.width/4), y+em*3.0)
	drawLabelRow(dc, "Kernel", sys.KernelVersion, float64(d.width/4), y+em*4.5)
	drawLabelRow(dc, "CPUs", formatCPURow(sys.CPUUsage, sys.CPUCores), float64(d.width/4), y+em*6.0)
	drawLabelRow(dc, "Memory", formatMemPct(sys.MemoryUsed, sys.MemoryTotal), float64(d.width/4), y+em*7.5)
	drawLabelRow(dc, "Processes", strconv.Itoa(sys.ProcessCount), float64(d.width/4), y+em*9.0)

	nw := float64(d.width/2 + 15)
	nwWidth := float64(d.width/2 - 15)
	drawBox(dc, nw, em*3.5, nwWidth, float64(d.height)-em*4, color.RGBA{30, 20, 30, 255}, color.RGBA{180, 0, 180, 255})
	drawTitleRow(dc, "Network", nw+nwWidth/2, em*3.5+12)

	dy := em * 4.5
	netVals := netLabelValues(net)
	drawLabelRow(dc, "v4gw", netVals[1], nw+nwWidth/2, dy)
	drawLabelRow(dc, "v6gw", netVals[2], nw+nwWidth/2, dy+em*1.5)
	for idx, ip := range net.IPAddresses {
		drawLabelRow(dc, "IP", ip, nw+nwWidth/2, dy+em*(3.0+float64(idx)*1.5))
	}
	for idx, dns := range net.DNSServers {
		drawLabelRow(dc, "DNS", dns, nw+nwWidth/2, dy+em*(float64(6+len(net.IPAddresses))+float64(idx)*1.5))
	}

	drawTabBar(dc, SystemPage, em, float64(d.height)-em)
}

func (d *Drawer) renderNetworkPage(dc *gg.Context, net *network.Info, sc float64) {
	em := sc * 14
	dc.SetRGBA255(51, 153, 128, 255)
	dc.DrawStringAnchored("Network", float64(d.width)/2, em, 0.5, 0)

	w := float64(d.width - 20)
	drawBox(dc, 10, em*3, w, float64(d.height)-em*4, color.RGBA{30, 20, 30, 255}, color.RGBA{180, 0, 180, 255})
	drawTitleRow(dc, "Network", float64(d.width)/2, em*3+12)

	nw := float64(d.width/2)
	dy := em * 4
	netVals := netLabelValues(net)
	drawLabelRow(dc, "v4gw", netVals[1], nw, dy)
	drawLabelRow(dc, "v6gw", netVals[2], nw, dy+em*1.5)
	for idx, ip := range net.IPAddresses {
		drawLabelRow(dc, "IP", ip, nw, dy+em*(3.0+float64(idx)*1.5))
	}
	for idx, dns := range net.DNSServers {
		drawLabelRow(dc, "DNS", dns, nw, dy+em*(float64(6+len(net.IPAddresses))+float64(idx)*1.5))
	}

	drawTabBar(dc, NetworkPage, em, float64(d.height)-em)
}

func (d *Drawer) renderRegisterPage(dc *gg.Context, registered bool, sc float64) {
	em := sc * 14
	title := "Register"
	if registered {
		title = "Registered"
	}
	dc.SetRGBA255(51, 153, 128, 255)
	dc.DrawStringAnchored(" "+title+" ", float64(d.width)/2, em, 0.5, 0)

	w := float64(d.width - 20)
	drawBox(dc, 10, em*3, w, float64(d.height)-em*4, color.RGBA{20, 30, 20, 255}, color.RGBA{180, 0, 180, 255})

	qrSize := 150
	qrX := float64((d.width - qrSize) / 2)
	qrY := em * 4

	dc.SetRGB(0.08, 0.08, 0.08)
	dc.DrawRectangle(qrX, qrY, float64(qrSize), float64(qrSize))
	dc.Fill()
	dc.SetRGB(0.3, 0.3, 0.3)
	dc.DrawRectangle(qrX, qrY, float64(qrSize), float64(qrSize))
	dc.Stroke()

	drawQRPattern(dc, qrX, qrY, float64(qrSize))

	if registered {
		did := d.config.SystemID
		if did == "" {
			did = "unknown"
		}
		dc.SetRGB(0, 0.78, 0)
		dc.DrawStringAnchored("Device already registered", float64(d.width)/2, qrY+float64(qrSize)+em, 0.5, 0.5)
		dc.SetRGB(0.5, 0.5, 0.5)
		dc.DrawStringAnchored(did, float64(d.width)/2, qrY+float64(qrSize)+em*2, 0.5, 0.5)
	} else {
		dc.SetRGB(1, 1, 1)
		dc.DrawStringAnchored("Scan QR to register device", float64(d.width)/2, qrY+float64(qrSize)+em, 0.5, 0.5)
	}

	drawTabBar(dc, RegisterPage, em, float64(d.height)-em)
}

func drawLabelRow(dc *gg.Context, label, value string, x float64, y float64) {
	dc.SetRGB(0, 0.7, 0.78)
	dc.DrawString(label, x, y)
	w, _ := dc.MeasureString(label)
	dc.SetRGB(0.78, 0.78, 0.78)
	dc.DrawString(value, x+w+5, y)
}

func drawSystemLabel(dc *gg.Context, label, value string, x float64, y float64) {
	dc.SetRGB(0, 0.7, 0.78)
	dc.DrawString(label, x, y)
	w, _ := dc.MeasureString(label)
	dc.SetRGB255(230, 230, 230)
	dc.DrawString(value, x+w+5, y)
}

func drawNetLabel(dc *gg.Context, label, value string, x float64, y float64) {
	dc.SetRGB255(200, 0, 200)
	dc.DrawString(label, x, y)
	w, _ := dc.MeasureString(label)
	dc.SetRGB(0.78, 0.78, 0.78)
	dc.DrawString(value, x+w+5, y)
}

func (d *Drawer) blit() error {
	dc := d.dc
	img := dc.Image().(*image.RGBA)
	for i, c := range img.Pix {
		d.buffer.Pix[i] = c
	}

	vinfo, err := d.fbDev.VarScreeninfo()
	if err != nil {
		return err
	}

	if vinfo.Bits_per_pixel == 32 {
		d.blitBGRA(vinfo)
	} else if vinfo.Bits_per_pixel == 16 {
		d.blitBGR565(vinfo)
	} else {
		for y := 0; y < d.height; y++ {
			srcOff := y * d.width * 4
			dstOff := y * d.fbDev.LineLength()
			for x := 0; x < d.width; x++ {
				s := srcOff + x*4
				dst := dstOff + x
				d.fbDev.MMap()[dst] = d.buffer.Pix[s]
			}
		}
	}
	return nil
}

func (d *Drawer) blitBGRA(vinfo fb.VarScreeninfo) {
	for y := 0; y < d.height; y++ {
		srcOff := y * d.width * 4
		dstOff := y * d.fbDev.LineLength()
		for x := 0; x < d.width; x++ {
			s := srcOff + x*4
			dst := dstOff + x*4
			d.fbDev.MMap()[dst] = d.buffer.Pix[s+2]
			d.fbDev.MMap()[dst+1] = d.buffer.Pix[s+1]
			d.fbDev.MMap()[dst+2] = d.buffer.Pix[s+0]
			d.fbDev.MMap()[dst+3] = d.buffer.Pix[s+3]
		}
	}
}

func (d *Drawer) blitBGR565(vinfo fb.VarScreeninfo) {
	for y := 0; y < d.height; y++ {
		srcOff := y * d.width * 4
		dstOff := y * d.fbDev.LineLength()
		for x := 0; x < d.width; x++ {
			s := srcOff + x*4
			dst := dstOff + x*2
			r := d.buffer.Pix[s] >> 3
			g := d.buffer.Pix[s+1] >> 2
			b := d.buffer.Pix[s+2] >> 3
			pix := (uint16(r) << 11) | (uint16(g) << 5) | uint16(b)
			d.fbDev.MMap()[dst] = byte(pix)
			d.fbDev.MMap()[dst+1] = byte(pix >> 8)
		}
	}
}

func drawBox(dc *gg.Context, x, y, w, h float64, bg, border color.RGBA) {
	dc.SetRGB(float64(bg.R)/255, float64(bg.G)/255, float64(bg.B)/255)
	dc.DrawRectangle(x, y, w, h)
	dc.Fill()
	dc.SetRGB(float64(border.R)/255, float64(border.G)/255, float64(border.B)/255)
	dc.Stroke()
}

func drawTitleRow(dc *gg.Context, title string, x float64, y float64) {
	dc.DrawStringAnchored(" "+title+" ", x, y, 0.5, 0)
}

func drawTabBar(dc *gg.Context, mode RenderMode, em float64, yBar float64) {
	dc.SetRGB(0.05, 0.05, 0.05)
	dc.DrawRectangle(0, yBar, float64(dc.Width()), em)
	dc.Fill()

	for i, m := range []RenderMode{DashboardMode, SystemPage, NetworkPage, RegisterPage} {
		names := []string{"1:Dashboard", "2:System", "3:Network", "4:Register"}
		active := m == mode
		if active {
			dc.SetRGB(0, 1, 0)
			dc.DrawRectangle(float64(20+i*150), yBar+2, 130, em-4)
			dc.Fill()
			dc.SetRGB(0, 1, 0)
		} else {
			dc.SetRGB(0.4, 0.4, 0.4)
		}
		dc.DrawStringAnchored(names[i], float64(20+i*150+65), yBar+em*0.7, 0, 0)
	}

	dc.SetRGB(1, 1, 1)
	dc.DrawStringAnchored("sys-wall", float64(dc.Width()-60), yBar+em*0.7, 1, 0)
}

func drawQRPattern(dc *gg.Context, x, y, size float64) {
	ds := 21
	cellW := size / float64(ds+2)
	dc.SetRGB(0.08, 0.08, 0.08)
	dc.DrawRectangle(x+cellW, y+cellW, size, size)
	dc.Fill()
	dc.SetRGB(0, 0, 0)
	for r := 0; r < ds; r++ {
		for c := 0; c < ds; c++ {
			topLeft := r < 7 && c < 7
			topRight := r < 7 && c >= ds-7
			botLeft := r >= ds-7 && c < 7
			if topLeft || topRight || botLeft {
				isBorder := r == 0 || r == 6 || c == 0 || c == 6 || r == ds-7 || c == ds-7 || r == ds-1 || c == ds-1
				isFill := r >= 2 && r <= 4 && c >= 2 && c <= 4
				if isBorder || isFill {
					dc.DrawRectangle(x+cellW+float64(c+1)*cellW, y+cellW+float64(r+1)*cellW, cellW, cellW)
					dc.Fill()
				}
			}
		}
	}
	for i := 0; i < ds*ds; i++ {
		if (i*7+3)%997 < 7 {
			row := i / ds
			col := i % ds
			isFinder := (row < 7 && col < 7) || (row < 7 && col >= ds-7) || (row >= ds-7 && col < 7)
			if !isFinder {
				dc.DrawRectangle(x+cellW+float64(col+1)*cellW, y+cellW+float64(row+1)*cellW, cellW, cellW)
				dc.Fill()
			}
		}
	}
}

func formatCPURow(pct float64, cores int) string {
	if pct > 0 {
		return strconv.FormatFloat(pct, 'f', 1, 64) + "% (" + strconv.Itoa(cores) + " cores)"
	}
	return strconv.Itoa(cores) + " cores idle"
}

func formatMemPct(used, total uint64) string {
	if total == 0 {
		return "0 MB"
	}
	pct := float64(used) / float64(total) * 100
	return strconv.FormatFloat(float64(used)/1048576.0, 'f', 0, 64) + " MB / " + strconv.FormatFloat(float64(total)/1048576.0, 'f', 0, 64) + " MB (" + strconv.FormatFloat(pct, 'f', 0, 64) + "%)"
}

func joinStrings(fields ...string) string {
	var s string
	for _, f := range fields {
		if f != "" {
			if s != "" {
				s += " "
			}
			s += f
		}
	}
	if s == "" {
		return "unknown"
	}
	return s
}

func netLabelValues(net *network.Info) []string {
	ipStr := joinStrings(net.IPAddresses...)
	if ipStr == "" {
		ipStr = "n/a"
	}
	gw4 := net.IPv4Gateway
	if gw4 == "" {
		gw4 = "n/a"
	}
	gw6 := net.IPv6Gateway
	if gw6 == "" {
		gw6 = "n/a"
	}
	dnsStr := joinStrings(net.DNSServers...)
	if dnsStr == "" {
		dnsStr = "n/a"
	}
	return []string{ipStr, gw4, gw6, dnsStr}
}
