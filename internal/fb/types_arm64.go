//go:build arm64
// +build arm64

package fb

type FixScreeninfo struct {
	Id           [16]int8
	Smem_start   uint32
	Smem_len     uint32
	Type         uint32
	Type_aux     uint32
	Visual       uint32
	Xpanstep     uint16
	Ypanstep     uint16
	Ywrapstep    uint16
	Pad_cgo_0    [2]byte
	Line_length  uint32
	Pad_cgo_1    [4]byte
	Mmio_start   uint32
	Mmio_len     uint32
	Accel        uint32
	Capabilities uint16
	Reserved     [2]uint16
	Pad_cgo_2    [2]byte
}

type Bitfield struct {
	Offset uint32
	Length uint32
	Right  uint32
}

type VarScreeninfo struct {
	Xres           uint32
	Yres           uint32
	Xres_virtual   uint32
	Yres_virtual   uint32
	Xoffset        uint32
	Yoffset        uint32
	Bits_per_pixel uint32
	Grayscale      uint32
	Red            Bitfield
	Green          Bitfield
	Blue           Bitfield
	Transp         Bitfield
	Nonstd         uint32
	Activate       uint32
	Height         uint32
	Width          uint32
	Accel_flags    uint32
	Pixclock       uint32
	Left_margin    uint32
	Right_margin   uint32
	Upper_margin   uint32
	Lower_margin   uint32
	Hsync_len      uint32
	Vsync_len      uint32
	Sync           uint32
	Vmode          uint32
	Rotate         uint32
	Colorspace     uint32
	Reserved       [4]uint32
}

const (
	FBIOGET_VSCREENINFO         = 0x4600
	FBIOPUT_VSCREENINFO         = 0x4601
	FBIOGET_FSCREENINFO         = 0x4602
	FBIOGETCMAP                 = 0x4604
	FBIOPUTCMAP                 = 0x4605
	FBIOPAN_DISPLAY             = 0x4606
	FBIO_WAITFORVSYNC           = 0x40044620
)
