//go:build windows

package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	wsOverlapped     = 0x00000000
	wsPopup          = 0x80000000
	wsChild          = 0x40000000
	wsVisible        = 0x10000000
	wsTabStop        = 0x00010000
	wsCaption        = 0x00C00000
	wsSysMenu        = 0x00080000
	wsMinimizeBox    = 0x00020000
	wsBorder         = 0x00800000
	wsExTopMost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExLayered      = 0x00080000
	wsExClientEdge   = 0x00000200
	bsOwnerDraw      = 0x0000000B
	esAutoHScroll    = 0x0080
	ssLeft           = 0x0000
	ssNoPrefix       = 0x0080
	odsSelected      = 0x0001
	dtCenter         = 0x0001
	dtVCenter        = 0x0004
	dtSingleLine     = 0x0020
	dtLeft           = 0x0000
	dtRight          = 0x0002
	dtNoPrefix       = 0x00000800
	dtEndEllipsis    = 0x00008000
	swHide           = 0
	swShow           = 5
	spiGetWorkArea   = 0x0030
	wmDestroy        = 0x0002
	wmClose          = 0x0010
	wmPaint          = 0x000F
	wmEraseBkgnd     = 0x0014
	wmDrawItem       = 0x002B
	wmSetFont        = 0x0030
	wmTimer          = 0x0113
	wmCommand        = 0x0111
	wmCtlColorStatic = 0x0138
	wmCtlColorEdit   = 0x0133
	wmMouseMove      = 0x0200
	wmLButtonDown    = 0x0201
	wmLButtonUp      = 0x0202
	wmMouseLeave     = 0x02A3
	wmApp            = 0x8000
	wmAppStatus      = wmApp + 1
	wmAppLog         = wmApp + 2
	wmAppCallStart   = wmApp + 3
	wmAppCallStop    = wmApp + 4
	wmAppToolsReady  = wmApp + 5
	wmAppPairMsg     = wmApp + 6
	idcArrow         = 32512
	idcHand          = 32649
	transparentBk    = 1
	nullPen          = 8
	psSolid          = 0
	mbOK             = 0x00000000
	mbYesNo          = 0x00000004
	mbIconInfo       = 0x00000040
	mbIconQuestion   = 0x00000020
	idYes            = 6
	dwmDarkMode      = 20
	dwmCornerPref    = 33
	dwmRound         = 2
	logPixelsX       = 88
	fwRegular        = 400
	fwSemiBold       = 600
	fwBold           = 700
	clearTypeQuality = 5
	defaultCharSet   = 1
	biRGB            = 0
	dibRGBColors     = 0
	tmeLeave         = 0x00000002
	srcCopy          = 0x00CC0020
	lwaAlpha         = 0x00000002
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040
	gradFillRectH    = 0
	gradFillRectV    = 1
	timerMainAnim    = 1
	timerPopAnim     = 2
)

// Control IDs
const (
	idBtnConnect    = 101
	idBtnWhatsApp   = 102
	idBtnAnswer     = 103
	idBtnEnd        = 104
	idBtnBack       = 105
	idBtnHome       = 106
	idBtnVolDown    = 107
	idBtnVolUp      = 108
	idChkCallAlert  = 110
	idChkScreenOff  = 111
	idChkAutoWA     = 112
	idChkPlayRing   = 113
	idChkAudio      = 114
	idChkUHID       = 115
	idChkAutoBoot   = 116
	idBtnPair       = 120
	idBtnInstall    = 121
	idBtnShortcut   = 122
	idBtnDisconnect = 123
	idBtnArrange    = 124
	idBtnUpdate     = 125
	idBtnPerfMode   = 126

	// Call popup buttons
	idPopAnswer = 201
	idPopMute   = 202
	idPopReject = 203

	// Pair dialog IDs
	idPairEditConn = 301
	idPairBtnConn  = 302
	idPairEditAddr = 303
	idPairEditCode = 304
	idPairBtnPair  = 305
	idPairBtnClose = 306
)

type rgb struct{ r, g, b int }

func (c rgb) colorRef() uint32 {
	r := clampInt(c.r, 0, 255)
	g := clampInt(c.g, 0, 255)
	b := clampInt(c.b, 0, 255)
	return uint32(r) | (uint32(g) << 8) | (uint32(b) << 16)
}

func lerpRGB(a, b rgb, t float64) rgb {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return rgb{
		r: int(math.Round(float64(a.r) + (float64(b.r)-float64(a.r))*t)),
		g: int(math.Round(float64(a.g) + (float64(b.g)-float64(a.g))*t)),
		b: int(math.Round(float64(a.b) + (float64(b.b)-float64(a.b))*t)),
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Studio Dark Aurora Palette
var (
	colBgTop      = rgb{11, 15, 25}
	colBgBot      = rgb{15, 22, 36}
	colCard       = rgb{21, 29, 45}
	colCardSoft   = rgb{26, 35, 53}
	colCardBorder = rgb{42, 54, 79}
	colInputBG    = rgb{17, 24, 39}
	colWhite      = rgb{248, 250, 252}
	colSoft       = rgb{203, 213, 225}
	colMuted      = rgb{148, 163, 184}
	colDim        = rgb{100, 116, 139}
	colBlueA      = rgb{37, 99, 235}
	colBlueB      = rgb{6, 182, 212}
	colBlueHovA   = rgb{59, 130, 246}
	colBlueHovB   = rgb{34, 211, 238}
	colWaA        = rgb{22, 163, 74}
	colWaB        = rgb{16, 185, 129}
	colWaHovA     = rgb{34, 197, 94}
	colWaHovB     = rgb{52, 211, 153}
	colGreenA     = rgb{5, 150, 105}
	colGreenB     = rgb{16, 185, 129}
	colRedA       = rgb{220, 38, 38}
	colRedB       = rgb{244, 63, 94}
	colSlate      = rgb{38, 49, 69}
	colSlateHov   = rgb{52, 66, 92}
	colCardBtn    = rgb{29, 39, 59}
	colCardBtnHov = rgb{42, 56, 82}
	colEmerald    = rgb{52, 211, 153}
	colAmber      = rgb{251, 191, 36}
	colRose       = rgb{251, 113, 133}
	colCyan       = rgb{34, 211, 238}
	colTrackOff   = rgb{42, 53, 74}
	colRippleW    = rgb{255, 255, 255}
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	dwmapi                  = syscall.NewLazyDLL("dwmapi.dll")
	msimg32                 = syscall.NewLazyDLL("msimg32.dll")
	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procPostMessageW        = user32.NewProc("PostMessageW")
	procSendMessageW        = user32.NewProc("SendMessageW")
	procLoadCursorW         = user32.NewProc("LoadCursorW")
	procSetCursor           = user32.NewProc("SetCursor")
	procBeginPaint          = user32.NewProc("BeginPaint")
	procEndPaint            = user32.NewProc("EndPaint")
	procFillRect            = user32.NewProc("FillRect")
	procDrawTextW           = user32.NewProc("DrawTextW")
	procInvalidateRect      = user32.NewProc("InvalidateRect")
	procUpdateWindow        = user32.NewProc("UpdateWindow")
	procSetWindowTextW      = user32.NewProc("SetWindowTextW")
	procGetWindowTextLenW   = user32.NewProc("GetWindowTextLengthW")
	procGetClientRect       = user32.NewProc("GetClientRect")
	procSystemParamsInfoW   = user32.NewProc("SystemParametersInfoW")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procMessageBoxW         = user32.NewProc("MessageBoxW")
	procSetDpiAwareCtx      = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetDpiAware         = user32.NewProc("SetProcessDPIAware")
	procGetDC               = user32.NewProc("GetDC")
	procReleaseDC           = user32.NewProc("ReleaseDC")
	procCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	procSetTimer            = user32.NewProc("SetTimer")
	procKillTimer           = user32.NewProc("KillTimer")
	procTrackMouseEvent     = user32.NewProc("TrackMouseEvent")
	procSetCapture          = user32.NewProc("SetCapture")
	procReleaseCapture      = user32.NewProc("ReleaseCapture")
	procSetLayeredWinAttr   = user32.NewProc("SetLayeredWindowAttributes")
	procSetWinPos           = user32.NewProc("SetWindowPos")
	procAdjustWindowRectEx  = user32.NewProc("AdjustWindowRectEx")
	procCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	procCreatePen           = gdi32.NewProc("CreatePen")
	procSelectObject        = gdi32.NewProc("SelectObject")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
	procDeleteDC            = gdi32.NewProc("DeleteDC")
	procCreateCompatibleDC  = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBmp = gdi32.NewProc("CreateCompatibleBitmap")
	procCreateRoundRectRgn  = gdi32.NewProc("CreateRoundRectRgn")
	procSelectClipRgn       = gdi32.NewProc("SelectClipRgn")
	procBitBlt              = gdi32.NewProc("BitBlt")
	procRoundRect           = gdi32.NewProc("RoundRect")
	procEllipse             = gdi32.NewProc("Ellipse")
	procRectangle           = gdi32.NewProc("Rectangle")
	procSetBkMode           = gdi32.NewProc("SetBkMode")
	procSetBkColor          = gdi32.NewProc("SetBkColor")
	procSetTextColor        = gdi32.NewProc("SetTextColor")
	procCreateFontIndirectW = gdi32.NewProc("CreateFontIndirectW")
	procGetStockObject      = gdi32.NewProc("GetStockObject")
	procGetDeviceCaps       = gdi32.NewProc("GetDeviceCaps")
	procCreateDIBSection    = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap        = gdi32.NewProc("CreateBitmap")
	procMoveToEx            = gdi32.NewProc("MoveToEx")
	procLineTo              = gdi32.NewProc("LineTo")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procDwmSetWinAttr       = dwmapi.NewProc("DwmSetWindowAttribute")
	procGradientFill        = msimg32.NewProc("GradientFill")
)

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

type msgStruct struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type paintStruct struct {
	HDC         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type drawItemStruct struct {
	CtlType    uint32
	CtlID      uint32
	ItemID     uint32
	ItemAction uint32
	ItemState  uint32
	_          uint32
	HwndItem   uintptr
	HDC        uintptr
	RcItem     rect
	ItemData   uintptr
}

type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type triVertex struct {
	X     int32
	Y     int32
	Red   uint16
	Green uint16
	Blue  uint16
	Alpha uint16
}

type gradientRect struct {
	UpperLeft  uint32
	LowerRight uint32
}

type trackMouseEvent struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type btnStyle struct {
	Text      string
	Color     uint32
	ColorDown uint32
	Font      uintptr
	Border    uint32
}

type uiItemKind int

const (
	itemButton uiItemKind = iota
	itemToggle
)

type uiItem struct {
	id         int
	kind       uiItemKind
	rc         rect
	label      string
	colA, colB rgb
	hovA, hovB rgb
	border     rgb
	hasBorder  bool
	radius     int32
	font       uintptr
	isHero     bool
	// Animated state
	hover  float64
	press  float64
	toggle float64
}

type ripple struct {
	rc       rect
	radius   int32
	cx, cy   int32
	progress float64
	baseCol  rgb
}

type App struct {
	hInstance uintptr
	hIcon     uintptr
	hCursorA  uintptr
	hCursorH  uintptr
	mainWnd   uintptr
	callWnd   uintptr
	pairWnd   uintptr

	dpi   int32
	cw    int32
	ch    int32
	popW  int32
	popH  int32

	// Offscreen double buffers
	memDC  uintptr
	memBmp uintptr
	memW   int32
	memH   int32

	popMemDC  uintptr
	popMemBmp uintptr
	popMemW   int32
	popMemH   int32

	// Native dialog brushes & fonts
	brMainBG  uintptr
	brInputBG uintptr
	fTitle    uintptr
	fSub      uintptr
	fBold     uintptr
	fBtn      uintptr
	fNorm     uintptr
	fSmall    uintptr
	fTiny     uintptr
	fCallBig  uintptr

	// Interactive canvas items (main & popup)
	items      []*uiItem
	popItems   []*uiItem
	hoverID    int
	pressID    int
	popHoverID int
	popPressID int
	tracking   bool
	popTrack   bool

	// Motion state
	phase      float64
	ripples    []ripple
	popRipples []ripple
	lastFrame  time.Time
	popMuted   bool
	popOpen    bool
	popSlide   float64 // 0 hidden -> 1 shown
	popTarget  float64
	popX       int32
	popYBase   int32

	// Pair dialog controls (native EDIT for seamless typing & Ctrl+V)
	btns       map[uintptr]btnStyle
	editConn   uintptr
	editPairA  uintptr
	editPairC  uintptr
	lblPairMsg uintptr

	// State protected by mu
	mu            sync.Mutex
	cfg           BridgeConfig
	tools         ToolPaths
	connected     bool
	currentDev    AdbDevice
	battery       int
	hasBattery    bool
	pingMs        int
	hasPing       bool
	callInfo      CallInfo
	lastCallState int
	logText       string
	pairMsg       string
	stopCh        chan struct{}
	busyInstall   bool
	busyConnect   bool
	busyUpdate    bool
	autoConnect   bool
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func setDarkTitleBar(hwnd uintptr) {
	dark := int32(1)
	_, _, _ = procDwmSetWinAttr.Call(hwnd, dwmDarkMode, uintptr(unsafe.Pointer(&dark)), 4)
	round := int32(dwmRound)
	_, _, _ = procDwmSetWinAttr.Call(hwnd, dwmCornerPref, uintptr(unsafe.Pointer(&round)), 4)
}

func initDPIAwareness() int32 {
	const perMonV2 = ^uintptr(3)
	r, _, _ := procSetDpiAwareCtx.Call(perMonV2)
	if r == 0 {
		_, _, _ = procSetDpiAware.Call()
	}
	hdc, _, _ := procGetDC.Call(0)
	dpi := int32(96)
	if hdc != 0 {
		d, _, _ := procGetDeviceCaps.Call(hdc, logPixelsX)
		if d > 0 {
			dpi = int32(d)
		}
		_, _, _ = procReleaseDC.Call(0, hdc)
	}
	return dpi
}

func (a *App) s(px int32) int32 {
	return (px*a.dpi + 48) / 96
}

func (a *App) mkRect(x, y, w, h int32) rect {
	return rect{Left: a.s(x), Top: a.s(y), Right: a.s(x + w), Bottom: a.s(y + h)}
}

func (a *App) makeFont(pt int32, weight int32) uintptr {
	var lf logFontW
	lf.Height = -((pt * a.dpi) / 72)
	lf.Weight = weight
	lf.CharSet = defaultCharSet
	lf.Quality = clearTypeQuality
	face, _ := syscall.UTF16FromString("Segoe UI")
	copy(lf.FaceName[:], face)
	h, _, _ := procCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	return h
}

func createAppIcon() uintptr {
	const size = 32
	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = size
	bi.BmiHeader.BiHeight = -size
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32
	bi.BmiHeader.BiCompression = biRGB

	var bits unsafe.Pointer
	hColor, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hColor == 0 || bits == nil {
		return 0
	}
	pixels := unsafe.Slice((*uint32)(bits), size*size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := 0, 0
			r := 8
			if x < r {
				dx = r - x
			} else if x >= size-r {
				dx = x - (size - r - 1)
			}
			if y < r {
				dy = r - y
			} else if y >= size-r {
				dy = y - (size - r - 1)
			}
			if dx*dx+dy*dy > r*r {
				pixels[y*size+x] = 0x00000000
				continue
			}
			isPhoneFrame := (x >= 10 && x <= 21 && y >= 6 && y <= 25) &&
				!(x >= 12 && x <= 19 && y >= 9 && y <= 21)
			isHomeDot := (x >= 14 && x <= 17 && y == 23)
			if isPhoneFrame || isHomeDot {
				pixels[y*size+x] = 0xFFFFFFFF
			} else {
				red := uint32(20 + (y*16)/size)
				green := uint32(99 + (x*100)/size)
				blue := uint32(235 - (y*20)/size)
				pixels[y*size+x] = 0xFF000000 | (red << 16) | (green << 8) | blue
			}
		}
	}
	var maskBits [size * 4]byte
	hMask, _, _ := procCreateBitmap.Call(size, size, 1, 1, uintptr(unsafe.Pointer(&maskBits[0])))
	ii := iconInfo{FIcon: 1, HbmMask: hMask, HbmColor: hColor}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	if hMask != 0 {
		_, _, _ = procDeleteObject.Call(hMask)
	}
	_, _, _ = procDeleteObject.Call(hColor)
	return hIcon
}

// ---------- GDI Drawing Helpers ----------

func fillSolidRect(hdc uintptr, rc rect, c rgb) {
	br, _, _ := procCreateSolidBrush.Call(uintptr(c.colorRef()))
	_, _, _ = procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), br)
	_, _, _ = procDeleteObject.Call(br)
}

func fillGradRect(hdc uintptr, rc rect, c1, c2 rgb, vertical bool) {
	verts := [2]triVertex{
		{X: rc.Left, Y: rc.Top, Red: uint16(c1.r << 8), Green: uint16(c1.g << 8), Blue: uint16(c1.b << 8)},
		{X: rc.Right, Y: rc.Bottom, Red: uint16(c2.r << 8), Green: uint16(c2.g << 8), Blue: uint16(c2.b << 8)},
	}
	gr := gradientRect{UpperLeft: 0, LowerRight: 1}
	mode := uintptr(gradFillRectH)
	if vertical {
		mode = gradFillRectV
	}
	_, _, _ = procGradientFill.Call(hdc, uintptr(unsafe.Pointer(&verts[0])), 2, uintptr(unsafe.Pointer(&gr)), 1, mode)
}

func fillRoundRect(hdc uintptr, rc rect, rad int32, fill rgb, border rgb, hasBorder bool) {
	br, _, _ := procCreateSolidBrush.Call(uintptr(fill.colorRef()))
	var pen uintptr
	if hasBorder {
		pen, _, _ = procCreatePen.Call(psSolid, 1, uintptr(border.colorRef()))
	} else {
		pen, _, _ = procGetStockObject.Call(nullPen)
	}
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	_, _, _ = procRoundRect.Call(hdc, uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right), uintptr(rc.Bottom), uintptr(rad*2), uintptr(rad*2))
	_, _, _ = procSelectObject.Call(hdc, oldBr)
	_, _, _ = procSelectObject.Call(hdc, oldPen)
	_, _, _ = procDeleteObject.Call(br)
	if hasBorder {
		_, _, _ = procDeleteObject.Call(pen)
	}
}

func fillRoundGrad(hdc uintptr, rc rect, rad int32, c1, c2 rgb, vertical bool) {
	rgn, _, _ := procCreateRoundRectRgn.Call(uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right+1), uintptr(rc.Bottom+1), uintptr(rad*2), uintptr(rad*2))
	if rgn != 0 {
		_, _, _ = procSelectClipRgn.Call(hdc, rgn)
		fillGradRect(hdc, rc, c1, c2, vertical)
		_, _, _ = procSelectClipRgn.Call(hdc, 0)
		_, _, _ = procDeleteObject.Call(rgn)
	} else {
		fillGradRect(hdc, rc, c1, c2, vertical)
	}
}

func fillCircle(hdc uintptr, cx, cy, r int32, fill rgb) {
	br, _, _ := procCreateSolidBrush.Call(uintptr(fill.colorRef()))
	pen, _, _ := procGetStockObject.Call(nullPen)
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	_, _, _ = procEllipse.Call(hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r))
	_, _, _ = procSelectObject.Call(hdc, oldBr)
	_, _, _ = procSelectObject.Call(hdc, oldPen)
	_, _, _ = procDeleteObject.Call(br)
}

func strokeCircle(hdc uintptr, cx, cy, r int32, col rgb, width int32) {
	nullBr, _, _ := procGetStockObject.Call(5) // NULL_BRUSH
	pen, _, _ := procCreatePen.Call(psSolid, uintptr(width), uintptr(col.colorRef()))
	oldBr, _, _ := procSelectObject.Call(hdc, nullBr)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	_, _, _ = procEllipse.Call(hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r), uintptr(cy+r))
	_, _, _ = procSelectObject.Call(hdc, oldBr)
	_, _, _ = procSelectObject.Call(hdc, oldPen)
	_, _, _ = procDeleteObject.Call(pen)
}

func drawTextAt(hdc uintptr, text string, rc rect, font uintptr, col rgb, flags uint32) {
	oldF, _, _ := procSelectObject.Call(hdc, font)
	_, _, _ = procSetBkMode.Call(hdc, transparentBk)
	_, _, _ = procSetTextColor.Call(hdc, uintptr(col.colorRef()))
	r := rc
	_, _, _ = procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(u16(text))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(flags|dtNoPrefix))
	_, _, _ = procSelectObject.Call(hdc, oldF)
}

func ptInRect(rc rect, x, y int32) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

func (a *App) ensureBuffer(hwnd uintptr, dcPtr *uintptr, bmpPtr *uintptr, wPtr, hPtr *int32, w, h int32) {
	if *dcPtr != 0 && *wPtr == w && *hPtr == h {
		return
	}
	if *bmpPtr != 0 {
		_, _, _ = procDeleteObject.Call(*bmpPtr)
		*bmpPtr = 0
	}
	if *dcPtr != 0 {
		_, _, _ = procDeleteDC.Call(*dcPtr)
		*dcPtr = 0
	}
	hdc, _, _ := procGetDC.Call(hwnd)
	memDC, _, _ := procCreateCompatibleDC.Call(hdc)
	memBmp, _, _ := procCreateCompatibleBmp.Call(hdc, uintptr(w), uintptr(h))
	_, _, _ = procSelectObject.Call(memDC, memBmp)
	_, _, _ = procReleaseDC.Call(hwnd, hdc)
	*dcPtr = memDC
	*bmpPtr = memBmp
	*wPtr = w
	*hPtr = h
}

// ---------- UI Item Construction ----------

func (a *App) initItems() {
	perfSz, perfBr, _, perfLbl := ResolvePerformancePreset(a.cfg.PerformanceMode)
	a.items = []*uiItem{
		// Hero Buttons
		{
			id: idBtnConnect, kind: itemButton, rc: a.mkRect(20, 186, 394, 46),
			label: "Connect Phone Screen (Wi-Fi / USB)",
			colA: colBlueA, colB: colBlueB, hovA: colBlueHovA, hovB: colBlueHovB,
			radius: a.s(12), font: a.fBtn, isHero: true,
		},
		{
			id: idBtnWhatsApp, kind: itemButton, rc: a.mkRect(20, 240, 394, 40),
			label: "Open WhatsApp Calls (Desktop / Web App)",
			colA: colWaA, colB: colWaB, hovA: colWaHovA, hovB: colWaHovB,
			radius: a.s(11), font: a.fBtn, isHero: true,
		},
		// Call Controls
		{
			id: idBtnAnswer, kind: itemButton, rc: a.mkRect(20, 308, 192, 38),
			label: "Receive Call",
			colA: colGreenA, colB: colGreenB, hovA: rgb{16, 185, 129}, hovB: rgb{52, 211, 153},
			radius: a.s(10), font: a.fBtn,
		},
		{
			id: idBtnEnd, kind: itemButton, rc: a.mkRect(222, 308, 192, 38),
			label: "Cancel / End Call",
			colA: colRedA, colB: colRedB, hovA: rgb{239, 68, 68}, hovB: rgb{251, 113, 133},
			radius: a.s(10), font: a.fBtn,
		},
		// Quick Nav Pills
		{
			id: idBtnBack, kind: itemButton, rc: a.mkRect(20, 354, 92, 32),
			label: "Back", colA: colSlate, colB: colSlate, hovA: colSlateHov, hovB: colSlateHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fNorm,
		},
		{
			id: idBtnHome, kind: itemButton, rc: a.mkRect(121, 354, 92, 32),
			label: "Home", colA: colSlate, colB: colSlate, hovA: colSlateHov, hovB: colSlateHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fNorm,
		},
		{
			id: idBtnVolDown, kind: itemButton, rc: a.mkRect(222, 354, 92, 32),
			label: "Vol -", colA: colSlate, colB: colSlate, hovA: colSlateHov, hovB: colSlateHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fNorm,
		},
		{
			id: idBtnVolUp, kind: itemButton, rc: a.mkRect(322, 354, 92, 32),
			label: "Vol +", colA: colSlate, colB: colSlate, hovA: colSlateHov, hovB: colSlateHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fNorm,
		},
		// Animated Sliding Toggle Switches (inside Preferences Card Y=402..526)
		{id: idChkCallAlert, kind: itemToggle, rc: a.mkRect(32, 412, 180, 24), label: "Call Alerts", toggle: boolF(a.cfg.EnableCallAlert)},
		{id: idChkScreenOff, kind: itemToggle, rc: a.mkRect(222, 412, 180, 24), label: "Screen Off Mode", toggle: boolF(a.cfg.TurnScreenOff)},
		{id: idChkAutoWA, kind: itemToggle, rc: a.mkRect(32, 440, 180, 24), label: "Auto WhatsApp", toggle: boolF(a.cfg.AutoLaunchWhatsApp)},
		{id: idChkPlayRing, kind: itemToggle, rc: a.mkRect(222, 440, 180, 24), label: "PC Ring Tone", toggle: boolF(a.cfg.PlayRingSoundOnPC)},
		{id: idChkAudio, kind: itemToggle, rc: a.mkRect(32, 468, 180, 24), label: "Reels Sound PC", toggle: boolF(a.cfg.EnableAudio)},
		{id: idChkUHID, kind: itemToggle, rc: a.mkRect(222, 468, 180, 24), label: "UHID Mouse Fix", toggle: boolF(a.cfg.UseUHIDMouse)},
		{id: idChkAutoBoot, kind: itemToggle, rc: a.mkRect(32, 496, 370, 24), label: "Start & Auto-Connect on PC Boot", toggle: boolF(a.cfg.StartWithWindows)},

		// FPS Mode Selector
		{
			id: idBtnPerfMode, kind: itemButton, rc: a.mkRect(20, 538, 394, 34),
			label: fmt.Sprintf("FPS Mode: %s  (%dp / %s)", perfLbl, perfSz, perfBr),
			colA: colCardSoft, colB: colSlate, hovA: colSlate, hovB: colSlateHov,
			border: rgb{56, 72, 102}, hasBorder: true, radius: a.s(10), font: a.fSmall,
		},
		// Utilities Grid
		{
			id: idBtnPair, kind: itemButton, rc: a.mkRect(20, 580, 192, 32),
			label: "Pair Wi-Fi (IP / Code)", colA: colCardBtn, colB: colCardBtn, hovA: colCardBtnHov, hovB: colCardBtnHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fSmall,
		},
		{
			id: idBtnInstall, kind: itemButton, rc: a.mkRect(222, 580, 192, 32),
			label: "Install scrcpy / WhatsApp", colA: colCardBtn, colB: colCardBtn, hovA: colCardBtnHov, hovB: colCardBtnHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fSmall,
		},
		{
			id: idBtnShortcut, kind: itemButton, rc: a.mkRect(20, 618, 192, 30),
			label: "Desktop Shortcut", colA: colCardBtn, colB: colCardBtn, hovA: colCardBtnHov, hovB: colCardBtnHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fSmall,
		},
		{
			id: idBtnDisconnect, kind: itemButton, rc: a.mkRect(222, 618, 192, 30),
			label: "Disconnect Wi-Fi", colA: colCardBtn, colB: colCardBtn, hovA: colCardBtnHov, hovB: colCardBtnHov,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fSmall,
		},
		{
			id: idBtnArrange, kind: itemButton, rc: a.mkRect(20, 654, 264, 32),
			label: "Arrange Unified View (Phone + WA)", colA: colSlate, colB: colCardBtn, hovA: colSlateHov, hovB: colSlate,
			border: colCardBorder, hasBorder: true, radius: a.s(9), font: a.fSmall,
		},
		{
			id: idBtnUpdate, kind: itemButton, rc: a.mkRect(294, 654, 120, 32),
			label: "Check Update", colA: rgb{28, 45, 78}, colB: rgb{22, 58, 95}, hovA: rgb{37, 70, 120}, hovB: rgb{29, 88, 140},
			border: rgb{56, 98, 155}, hasBorder: true, radius: a.s(9), font: a.fSmall,
		},
	}

	a.popItems = []*uiItem{
		{
			id: idPopAnswer, kind: itemButton, rc: a.mkRect(18, 94, 126, 40),
			label: "Receive Call", colA: colGreenA, colB: colGreenB, hovA: rgb{16, 185, 129}, hovB: rgb{52, 211, 153},
			radius: a.s(10), font: a.fBtn,
		},
		{
			id: idPopMute, kind: itemButton, rc: a.mkRect(154, 94, 108, 40),
			label: "Mute", colA: colSlate, colB: colSlate, hovA: colSlateHov, hovB: colSlateHov,
			border: colCardBorder, hasBorder: true, radius: a.s(10), font: a.fBtn,
		},
		{
			id: idPopReject, kind: itemButton, rc: a.mkRect(272, 94, 114, 40),
			label: "Cancel", colA: colRedA, colB: colRedB, hovA: rgb{239, 68, 68}, hovB: rgb{251, 113, 133},
			radius: a.s(10), font: a.fBtn,
		},
	}
}

func boolF(b bool) float64 {
	if b {
		return 1.0
	}
	return 0.0
}

func (a *App) findItem(list []*uiItem, id int) *uiItem {
	for _, it := range list {
		if it.id == id {
			return it
		}
	}
	return nil
}

func (a *App) isChecked(id int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch id {
	case idChkCallAlert:
		return a.cfg.EnableCallAlert
	case idChkScreenOff:
		return a.cfg.TurnScreenOff
	case idChkAutoWA:
		return a.cfg.AutoLaunchWhatsApp
	case idChkPlayRing:
		return a.cfg.PlayRingSoundOnPC
	case idChkAudio:
		return a.cfg.EnableAudio
	case idChkUHID:
		return a.cfg.UseUHIDMouse
	case idChkAutoBoot:
		return a.cfg.StartWithWindows
	}
	return false
}

// ---------- Animation Loop ----------

func (a *App) stepAnimations() bool {
	now := time.Now()
	dt := now.Sub(a.lastFrame).Seconds()
	if dt <= 0 || dt > 0.1 {
		dt = 0.016
	}
	a.lastFrame = now
	a.phase += dt

	animRate := dt * 11.0
	needsFast := false

	for _, it := range a.items {
		tHov := 0.0
		if it.id == a.hoverID {
			tHov = 1.0
		}
		tPrs := 0.0
		if it.id == a.pressID {
			tPrs = 1.0
		}
		it.hover += (tHov - it.hover) * clampFloat(animRate, 0, 1)
		it.press += (tPrs - it.press) * clampFloat(dt*18.0, 0, 1)
		if math.Abs(tHov-it.hover) > 0.01 || math.Abs(tPrs-it.press) > 0.01 {
			needsFast = true
		}
		if it.kind == itemToggle {
			target := boolF(a.isChecked(it.id))
			it.toggle += (target - it.toggle) * clampFloat(dt*14.0, 0, 1)
			if math.Abs(target-it.toggle) > 0.01 {
				needsFast = true
			}
		}
	}

	alive := a.ripples[:0]
	for _, rp := range a.ripples {
		rp.progress += dt * 2.6
		if rp.progress < 1.0 {
			alive = append(alive, rp)
			needsFast = true
		}
	}
	a.ripples = alive

	// Popup items & slide animation
	if a.callWnd != 0 {
		if a.popOpen || a.popSlide > 0.01 {
			diff := a.popTarget - a.popSlide
			if math.Abs(diff) > 0.008 {
				a.popSlide += diff * clampFloat(dt*10.0, 0, 1)
				a.applyPopupSlide()
				needsFast = true
			} else {
				a.popSlide = a.popTarget
				a.applyPopupSlide()
				if a.popTarget == 0 {
					_, _, _ = procShowWindow.Call(a.popWndHandle(), swHide)
				}
			}
		}
		for _, it := range a.popItems {
			tHov := 0.0
			if it.id == a.popHoverID {
				tHov = 1.0
			}
			tPrs := 0.0
			if it.id == a.popPressID {
				tPrs = 1.0
			}
			it.hover += (tHov - it.hover) * clampFloat(animRate, 0, 1)
			it.press += (tPrs - it.press) * clampFloat(dt*18.0, 0, 1)
			if math.Abs(tHov-it.hover) > 0.01 || math.Abs(tPrs-it.press) > 0.01 {
				needsFast = true
			}
		}
		palive := a.popRipples[:0]
		for _, rp := range a.popRipples {
			rp.progress += dt * 2.8
			if rp.progress < 1.0 {
				palive = append(palive, rp)
				needsFast = true
			}
		}
		a.popRipples = palive
	}

	return needsFast
}

func (a *App) popWndHandle() uintptr { return a.callWnd }

func (a *App) applyPopupSlide() {
	if a.callWnd == 0 {
		return
	}
	// Smooth cubic ease-out slide-up + alpha fade
	t := clampFloat(a.popSlide, 0, 1)
	ease := 1.0 - math.Pow(1.0-t, 3)
	offsetY := int32(math.Round((1.0 - ease) * float64(a.s(42))))
	alpha := byte(clampInt(int(math.Round(ease*255)), 0, 255))
	_, _, _ = procSetLayeredWinAttr.Call(a.callWnd, 0, uintptr(alpha), lwaAlpha)
	_, _, _ = procSetWinPos.Call(a.callWnd, ^uintptr(0), uintptr(a.popX), uintptr(a.popYBase+offsetY), uintptr(a.popW), uintptr(a.popH), swpNoActivate)
}

// ---------- Main Canvas Rendering ----------

func (a *App) drawButtonItem(hdc uintptr, it *uiItem, ripples []ripple, parentBG rgb) {
	rc := it.rc
	// Subtle tactile sink on click
	sink := int32(math.Round(it.press * float64(a.s(1))))
	rc.Top += sink
	rc.Bottom += sink

	c1 := lerpRGB(it.colA, it.hovA, it.hover)
	c2 := lerpRGB(it.colB, it.hovB, it.hover)
	if it.press > 0.01 {
		c1 = lerpRGB(c1, rgb{0, 0, 0}, it.press*0.18)
		c2 = lerpRGB(c2, rgb{0, 0, 0}, it.press*0.18)
	}

	// Soft outer glow behind hero buttons on hover
	if it.isHero && it.hover > 0.05 {
		glowRC := rect{Left: rc.Left - a.s(1), Top: rc.Top - a.s(1), Right: rc.Right + a.s(1), Bottom: rc.Bottom + a.s(1)}
		glow := lerpRGB(parentBG, c2, 0.35*it.hover)
		fillRoundRect(hdc, glowRC, it.radius+a.s(1), glow, glow, false)
	}

	if c1 == c2 {
		bCol := it.border
		if it.hasBorder && it.hover > 0.01 {
			bCol = lerpRGB(it.border, colCyan, it.hover*0.35)
		}
		fillRoundRect(hdc, rc, it.radius, c1, bCol, it.hasBorder)
	} else {
		fillRoundGrad(hdc, rc, it.radius, c1, c2, false)
		// Subtle glossy top highlight shimmer on hero buttons
		if it.isHero {
			shimmerPos := math.Mod(a.phase*0.42, 2.2) - 0.5
			if shimmerPos >= 0 && shimmerPos <= 1.0 {
				sw := (rc.Right - rc.Left) / 5
				sx := rc.Left + int32(float64(rc.Right-rc.Left)*shimmerPos) - sw/2
				sRC := rect{Left: sx, Top: rc.Top, Right: sx + sw, Bottom: rc.Bottom}
				if sRC.Left < rc.Left {
					sRC.Left = rc.Left
				}
				if sRC.Right > rc.Right {
					sRC.Right = rc.Right
				}
				if sRC.Right > sRC.Left {
					rgn, _, _ := procCreateRoundRectRgn.Call(uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right+1), uintptr(rc.Bottom+1), uintptr(it.radius*2), uintptr(it.radius*2))
					if rgn != 0 {
						_, _, _ = procSelectClipRgn.Call(hdc, rgn)
						fillGradRect(hdc, sRC, lerpRGB(c1, colWhite, 0.16), lerpRGB(c2, colWhite, 0.03), false)
						_, _, _ = procSelectClipRgn.Call(hdc, 0)
						_, _, _ = procDeleteObject.Call(rgn)
					}
				}
			}
		}
		if it.hasBorder {
			bCol := lerpRGB(it.border, colCyan, it.hover*0.45)
			pen, _, _ := procCreatePen.Call(psSolid, 1, uintptr(bCol.colorRef()))
			nullBr, _, _ := procGetStockObject.Call(5)
			ob, _, _ := procSelectObject.Call(hdc, nullBr)
			op, _, _ := procSelectObject.Call(hdc, pen)
			_, _, _ = procRoundRect.Call(hdc, uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right), uintptr(rc.Bottom), uintptr(it.radius*2), uintptr(it.radius*2))
			_, _, _ = procSelectObject.Call(hdc, ob)
			_, _, _ = procSelectObject.Call(hdc, op)
			_, _, _ = procDeleteObject.Call(pen)
		}
	}

	// Expanding material ripple inside clipped button
	for _, rp := range ripples {
		if rp.rc.Left == it.rc.Left && rp.rc.Top == it.rc.Top {
			maxR := float64(rc.Right-rc.Left) * 0.72
			rr := int32(maxR * rp.progress)
			alpha := (1.0 - rp.progress) * 0.28
			if rr > 2 && alpha > 0.01 {
				rgn, _, _ := procCreateRoundRectRgn.Call(uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right+1), uintptr(rc.Bottom+1), uintptr(it.radius*2), uintptr(it.radius*2))
				if rgn != 0 {
					_, _, _ = procSelectClipRgn.Call(hdc, rgn)
					fillCircle(hdc, rp.cx, rp.cy, rr, lerpRGB(c1, colRippleW, alpha))
					_, _, _ = procSelectClipRgn.Call(hdc, 0)
					_, _, _ = procDeleteObject.Call(rgn)
				}
			}
		}
	}

	// FPS Mode speed indicator bars on the right side
	labelRC := rc
	if it.id == idBtnPerfMode {
		a.mu.Lock()
		mode := a.cfg.PerformanceMode
		a.mu.Unlock()
		activeBars := 2
		switch mode {
		case "ultra":
			activeBars = 1
		case "smooth":
			activeBars = 2
		case "balanced":
			activeBars = 3
		case "hd":
			activeBars = 4
		}
		bx := rc.Right - a.s(54)
		by := rc.Bottom - a.s(10)
		for i := 0; i < 4; i++ {
			bh := a.s(int32(5 + i*3))
			col := rgb{64, 78, 102}
			if i < activeBars {
				if activeBars <= 2 {
					col = colEmerald
				} else if activeBars == 3 {
					col = colCyan
				} else {
					col = colAmber
				}
			}
			fillRoundRect(hdc, rect{Left: bx + a.s(int32(i*9)), Top: by - bh, Right: bx + a.s(int32(i*9+6)), Bottom: by}, a.s(2), col, col, false)
		}
		labelRC.Left += a.s(14)
		labelRC.Right -= a.s(62)
		drawTextAt(hdc, it.label, labelRC, it.font, colWhite, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
		return
	}

	drawTextAt(hdc, it.label, labelRC, it.font, colWhite, dtCenter|dtVCenter|dtSingleLine|dtEndEllipsis)
}

func (a *App) drawToggleItem(hdc uintptr, it *uiItem) {
	rc := it.rc
	tw := a.s(36)
	th := a.s(20)
	midY := (rc.Top + rc.Bottom) / 2
	trackRC := rect{Left: rc.Left, Top: midY - th/2, Right: rc.Left + tw, Bottom: midY + th/2}

	onCol := rgb{37, 99, 235}
	if it.id == idChkCallAlert || it.id == idChkAutoBoot {
		onCol = rgb{16, 185, 129}
	}
	trackCol := lerpRGB(colTrackOff, onCol, it.toggle)
	bdrCol := lerpRGB(colCardBorder, lerpRGB(onCol, colWhite, 0.25), it.toggle)
	if it.hover > 0.05 {
		bdrCol = lerpRGB(bdrCol, colCyan, it.hover*0.5)
	}
	fillRoundRect(hdc, trackRC, th/2, trackCol, bdrCol, true)

	// Smoothly sliding circular thumb
	pad := a.s(3)
	thumbR := (th - pad*2) / 2
	minX := trackRC.Left + pad + thumbR
	maxX := trackRC.Right - pad - thumbR
	tx := minX + int32(math.Round(float64(maxX-minX)*it.toggle))
	fillCircle(hdc, tx, midY, thumbR, colWhite)

	txtCol := lerpRGB(colMuted, colWhite, math.Max(it.toggle*0.7, it.hover*0.85))
	txtRC := rect{Left: trackRC.Right + a.s(10), Top: rc.Top, Right: rc.Right, Bottom: rc.Bottom}
	drawTextAt(hdc, it.label, txtRC, a.fSmall, txtCol, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
}

func (a *App) paintMainCanvas() {
	if a.mainWnd == 0 {
		return
	}
	a.ensureBuffer(a.mainWnd, &a.memDC, &a.memBmp, &a.memW, &a.memH, a.cw, a.ch)
	hdc := a.memDC

	// 1. Deep studio dark vertical gradient background
	full := rect{Left: 0, Top: 0, Right: a.cw, Bottom: a.ch}
	fillGradRect(hdc, full, colBgTop, colBgBot, true)

	// 2. Animated top aurora shimmer line (4px)
	tWave := 0.5 + 0.5*math.Sin(a.phase*1.6)
	aurL := lerpRGB(colBlueA, colEmerald, tWave)
	aurR := lerpRGB(colCyan, rgb{139, 92, 246}, 1.0-tWave)
	fillGradRect(hdc, rect{Left: 0, Top: 0, Right: a.cw, Bottom: a.s(4)}, aurL, aurR, false)

	// 3. Header Brand Icon + Title + Version Pill
	iconRC := a.mkRect(20, 18, 36, 36)
	fillRoundGrad(hdc, iconRC, a.s(10), colBlueA, colBlueB, true)
	// Crisp inner phone silhouette
	phRC := a.mkRect(31, 24, 14, 24)
	fillRoundRect(hdc, phRC, a.s(3), colWhite, colWhite, false)
	fillRoundRect(hdc, a.mkRect(33, 27, 10, 16), a.s(2), colBlueA, colBlueA, false)
	fillCircle(hdc, a.s(38), a.s(45), a.s(1), colBlueB)

	drawTextAt(hdc, "Android-PC Bridge", a.mkRect(66, 15, 220, 26), a.fTitle, colWhite, dtLeft|dtVCenter|dtSingleLine)
	// Pill version badge
	vRC := a.mkRect(274, 19, 54, 20)
	fillRoundRect(hdc, vRC, a.s(10), rgb{24, 44, 78}, rgb{56, 110, 180}, true)
	drawTextAt(hdc, "v"+AppVersion, vRC, a.fTiny, colCyan, dtCenter|dtVCenter|dtSingleLine)
	drawTextAt(hdc, "Wi-Fi / USB  •  SIM + WhatsApp  •  No Bluetooth", a.mkRect(66, 41, 340, 16), a.fTiny, colMuted, dtLeft|dtVCenter|dtSingleLine)

	// 4. Read snapshot of state
	a.mu.Lock()
	tools := a.tools
	conn := a.connected
	dev := a.currentDev
	batt := a.battery
	hasBatt := a.hasBattery
	pingMs := a.pingMs
	hasPing := a.hasPing
	call := a.callInfo
	logTxt := a.logText
	busyConn := a.busyConnect
	busyInst := a.busyInstall
	busyUpd := a.busyUpdate
	a.mu.Unlock()

	// 5. Hero Status Card with Animated Breathing Border & Concentric Radar Dot
	cardRC := a.mkRect(20, 74, 394, 98)
	var accent rgb
	statusText := "Disconnected"
	if tools.Scrcpy == "" || tools.Adb == "" {
		accent = colAmber
		statusText = "Setup Needed — click Install"
	} else if busyConn {
		accent = colCyan
		statusText = "Connecting to phone..."
	} else if call.State == 1 {
		accent = colEmerald
		statusText = "RINGING!"
	} else if conn {
		accent = colEmerald
		mode := "USB"
		if dev.IsWifi {
			mode = "Wi-Fi"
		}
		statusText = "Connected (" + mode + ")"
	} else {
		accent = colRose
	}

	pulseSpeed := 2.4
	if call.State == 1 || busyConn {
		pulseSpeed = 6.0
	}
	pulse := 0.5 + 0.5*math.Sin(a.phase*pulseSpeed)
	bdrCol := lerpRGB(colCardBorder, accent, 0.25+0.42*pulse)
	if call.State == 1 {
		bdrCol = lerpRGB(colEmerald, colWhite, 0.2*pulse)
	}
	fillRoundRect(hdc, cardRC, a.s(14), colCard, bdrCol, true)
	// Subtle animated top card glow bar
	if busyConn || busyInst || busyUpd {
		barW := (cardRC.Right - cardRC.Left) / 3
		p := math.Mod(a.phase*1.1, 1.4) - 0.2
		bx := cardRC.Left + int32(float64(cardRC.Right-cardRC.Left)*p)
		sRC := rect{Left: bx, Top: cardRC.Top + a.s(1), Right: bx + barW, Bottom: cardRC.Top + a.s(4)}
		if sRC.Left < cardRC.Left+a.s(10) {
			sRC.Left = cardRC.Left + a.s(10)
		}
		if sRC.Right > cardRC.Right-a.s(10) {
			sRC.Right = cardRC.Right - a.s(10)
		}
		if sRC.Right > sRC.Left {
			fillGradRect(hdc, sRC, colCard, accent, false)
		}
	}

	// Pulsing radar dot
	dotX, dotY := a.s(42), a.s(98)
	ringWave := math.Mod(a.phase*(0.85+boolF(call.State == 1)*1.3), 1.0)
	ringR := a.s(6) + int32(ringWave*float64(a.s(11)))
	ringCol := lerpRGB(accent, colCard, ringWave)
	strokeCircle(hdc, dotX, dotY, ringR, ringCol, 1)
	fillCircle(hdc, dotX, dotY, a.s(5), accent)
	drawTextAt(hdc, statusText, a.mkRect(58, 86, 250, 24), a.fBold, accent, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	// Telemetry Pills inside Status Card (Battery + Ping)
	if conn && hasBatt {
		bCol := colEmerald
		if batt <= 20 {
			bCol = colRose
		} else if batt <= 45 {
			bCol = colAmber
		}
		bpRC := a.mkRect(334, 87, 66, 22)
		fillRoundRect(hdc, bpRC, a.s(11), colCardSoft, colCardBorder, true)
		// Tiny battery bar icon
		fillRoundRect(hdc, a.mkRect(342, 93, 16, 10), a.s(2), colDim, bCol, true)
		fillW := int32(math.Round(12.0 * float64(batt) / 100.0))
		if fillW > 0 {
			fillSolidRect(hdc, a.mkRect(344, 95, fillW, 6), bCol)
		}
		drawTextAt(hdc, fmt.Sprintf("%d%%", batt), a.mkRect(360, 88, 36, 20), a.fTiny, colWhite, dtCenter|dtVCenter|dtSingleLine)
	}

	modelTxt := "No device attached"
	if conn {
		modelTxt = dev.Model
		if modelTxt == "" {
			modelTxt = dev.Serial
		}
	}
	drawTextAt(hdc, modelTxt, a.mkRect(36, 114, 245, 20), a.fNorm, colSoft, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	if conn && dev.IsWifi && hasPing {
		pCol := colEmerald
		if pingMs >= 50 {
			pCol = colRose
		} else if pingMs >= 22 {
			pCol = colAmber
		}
		ppRC := a.mkRect(310, 113, 90, 22)
		fillRoundRect(hdc, ppRC, a.s(11), colCardSoft, lerpRGB(colCardBorder, pCol, 0.35), true)
		drawTextAt(hdc, fmt.Sprintf("Ping %dms", pingMs), ppRC, a.fTiny, pCol, dtCenter|dtVCenter|dtSingleLine)
	}

	// Call line
	callTxt := "Call: Idle"
	callCol := colMuted
	appTag := ""
	if call.AppName != "" {
		appTag = "[" + call.AppName + "] "
	}
	if call.State == 1 {
		callCol = colEmerald
		if call.Number != "" {
			callTxt = "RINGING: " + appTag + call.Number
		} else {
			callTxt = "RINGING: " + appTag + "Check phone"
		}
	} else if call.State == 2 {
		callCol = colCyan
		callTxt = "In Call: " + appTag + call.Number
	}
	drawTextAt(hdc, callTxt, a.mkRect(36, 138, 362, 22), a.fSmall, callCol, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	// 6. Section labels
	drawTextAt(hdc, "QUICK CALL & NAVIGATION", a.mkRect(22, 290, 280, 14), a.fTiny, colDim, dtLeft|dtVCenter|dtSingleLine)

	// 7. Preferences Card container
	prefRC := a.mkRect(20, 400, 394, 130)
	fillRoundRect(hdc, prefRC, a.s(14), colCard, colCardBorder, true)

	// 8. Draw all interactive items (buttons + animated toggles)
	for _, it := range a.items {
		if it.kind == itemButton {
			a.drawButtonItem(hdc, it, a.ripples, colBgBot)
		} else {
			a.drawToggleItem(hdc, it)
		}
	}

	// 9. Footer Status Pill
	footRC := a.mkRect(20, 694, 394, 24)
	fillRoundRect(hdc, footRC, a.s(8), rgb{15, 22, 34}, rgb{28, 38, 56}, true)
	drawTextAt(hdc, logTxt, a.mkRect(30, 694, 374, 24), a.fTiny, colMuted, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	// Blit atomically to screen — zero flicker!
	var ps paintStruct
	dst, _, _ := procBeginPaint.Call(a.mainWnd, uintptr(unsafe.Pointer(&ps)))
	_, _, _ = procBitBlt.Call(dst, 0, 0, uintptr(a.cw), uintptr(a.ch), hdc, 0, 0, srcCopy)
	_, _, _ = procEndPaint.Call(a.mainWnd, uintptr(unsafe.Pointer(&ps)))
}

// ---------- Incoming Call Popup Rendering ----------

func (a *App) paintCallPopup() {
	if a.callWnd == 0 {
		return
	}
	a.ensureBuffer(a.callWnd, &a.popMemDC, &a.popMemBmp, &a.popMemW, &a.popMemH, a.popW, a.popH)
	hdc := a.popMemDC

	a.mu.Lock()
	call := a.callInfo
	a.mu.Unlock()

	accent := colEmerald
	if a.popMuted {
		accent = colAmber
	}
	pulse := 0.5 + 0.5*math.Sin(a.phase*6.0)
	bdr := lerpRGB(colCardBorder, accent, 0.45+0.4*pulse)
	fillRoundRect(hdc, rect{Left: 0, Top: 0, Right: a.popW, Bottom: a.popH}, a.s(14), colCard, bdr, true)

	// Top glowing strip
	fillGradRect(hdc, rect{Left: a.s(14), Top: 0, Right: a.popW - a.s(14), Bottom: a.s(4)}, accent, colCyan, false)

	// Animated ringing concentric avatar badge
	ax, ay := a.s(44), a.s(48)
	wave := math.Mod(a.phase*1.7, 1.0)
	strokeCircle(hdc, ax, ay, a.s(18)+int32(wave*float64(a.s(12))), lerpRGB(accent, colCard, wave), 2)
	fillCircle(hdc, ax, ay, a.s(18), lerpRGB(colCardSoft, accent, 0.28))
	drawTextAt(hdc, "C", rect{Left: ax - a.s(14), Top: ay - a.s(14), Right: ax + a.s(14), Bottom: ay + a.s(14)}, a.fBold, accent, dtCenter|dtVCenter|dtSingleLine)

	titleTxt := "INCOMING PHONE CALL"
	if a.popMuted {
		titleTxt = "MUTED — CALL STILL RINGING"
	} else if call.AppName != "" && call.AppName != "Phone" {
		titleTxt = "INCOMING " + strings.ToUpper(call.AppName) + " CALL"
	}
	numTxt := call.Number
	if numTxt == "" {
		numTxt = "Check phone screen"
	}

	drawTextAt(hdc, titleTxt, a.mkRect(74, 22, 310, 20), a.fSmall, accent, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
	drawTextAt(hdc, numTxt, a.mkRect(74, 44, 310, 32), a.fCallBig, colWhite, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

	for _, it := range a.popItems {
		a.drawButtonItem(hdc, it, a.popRipples, colCard)
	}

	var ps paintStruct
	dst, _, _ := procBeginPaint.Call(a.callWnd, uintptr(unsafe.Pointer(&ps)))
	_, _, _ = procBitBlt.Call(dst, 0, 0, uintptr(a.popW), uintptr(a.popH), hdc, 0, 0, srcCopy)
	_, _, _ = procEndPaint.Call(a.callWnd, uintptr(unsafe.Pointer(&ps)))
}

// ---------- Actions ----------

func (a *App) postLog(msg string) {
	a.mu.Lock()
	a.logText = msg
	a.mu.Unlock()
	if a.mainWnd != 0 {
		_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppLog, 0, 0)
	}
}

func (a *App) handleMainClick(id int) {
	switch id {
	case idBtnConnect:
		a.doConnect()
	case idBtnWhatsApp:
		a.postLog(openWhatsAppDesktop())
	case idBtnArrange:
		a.postLog(arrangeUnifiedWorkspace(a.mainWnd))
	case idBtnUpdate:
		a.doCheckUpdate(false)
	case idBtnAnswer:
		a.sendKeyAsync("5")
		bringScrcpyToFront()
		a.hideCallPopup()
	case idBtnEnd:
		a.sendKeyAsync("6")
		a.hideCallPopup()
	case idBtnBack:
		a.sendKeyAsync("4")
	case idBtnHome:
		a.sendKeyAsync("3")
	case idBtnVolDown:
		a.sendKeyAsync("25")
	case idBtnVolUp:
		a.sendKeyAsync("24")
	case idChkCallAlert:
		a.mu.Lock()
		a.cfg.EnableCallAlert = !a.cfg.EnableCallAlert
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
		if !cfg.EnableCallAlert {
			a.hideCallPopup()
		}
	case idChkScreenOff:
		a.mu.Lock()
		a.cfg.TurnScreenOff = !a.cfg.TurnScreenOff
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
		a.restartScrcpyIfOpen("Screen-off setting applied!")
	case idChkAutoWA:
		a.mu.Lock()
		a.cfg.AutoLaunchWhatsApp = !a.cfg.AutoLaunchWhatsApp
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
	case idChkPlayRing:
		a.mu.Lock()
		a.cfg.PlayRingSoundOnPC = !a.cfg.PlayRingSoundOnPC
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
	case idChkAudio:
		a.mu.Lock()
		a.cfg.EnableAudio = !a.cfg.EnableAudio
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
		if cfg.EnableAudio {
			a.restartScrcpyIfOpen("PC audio ON — Reels/videos play on PC!")
		} else {
			a.restartScrcpyIfOpen("PC audio OFF — Reels/videos stay on phone.")
		}
	case idChkUHID:
		a.mu.Lock()
		a.cfg.UseUHIDMouse = !a.cfg.UseUHIDMouse
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
		a.restartScrcpyIfOpen("Mouse mode updated!")
	case idChkAutoBoot:
		a.mu.Lock()
		newVal := !a.cfg.StartWithWindows
		a.cfg.StartWithWindows = newVal
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
		if err := setStartWithWindows(newVal); err != nil {
			a.postLog("Auto-start error: " + err.Error())
		} else if newVal {
			a.postLog("Auto-Connect ON! Launches when PC turns on.")
		} else {
			a.postLog("Auto-Connect on PC boot turned OFF.")
		}
	case idBtnPerfMode:
		a.mu.Lock()
		a.cfg.PerformanceMode = NextPerformanceMode(a.cfg.PerformanceMode)
		sz, br, fps, lbl := ResolvePerformancePreset(a.cfg.PerformanceMode)
		a.cfg.MaxSize = sz
		a.cfg.VideoBitRate = br
		a.cfg.MaxFPS = fps
		cfg := a.cfg
		a.mu.Unlock()
		_ = SaveConfigToPath(ConfigFilePath(), cfg)
		if it := a.findItem(a.items, idBtnPerfMode); it != nil {
			it.label = fmt.Sprintf("FPS Mode: %s  (%dp / %s)", lbl, sz, br)
		}
		a.restartScrcpyIfOpen("Mode: " + lbl + " applied!")
	case idBtnPair:
		a.showPairDialog()
	case idBtnInstall:
		a.doInstallScrcpyOrWA()
	case idBtnShortcut:
		go func() {
			p, err := createDesktopShortcut()
			if err != nil {
				a.postLog("Shortcut error: " + err.Error())
			} else {
				a.postLog("Shortcut created: " + p)
			}
		}()
	case idBtnDisconnect:
		go func() {
			a.mu.Lock()
			adb := a.tools.Adb
			a.mu.Unlock()
			if adb != "" {
				_, _, _ = runAdb(adb, 5*time.Second, "disconnect")
			}
			a.hideCallPopup()
			a.postLog("Disconnected Wi-Fi ADB session.")
		}()
	}
}

func (a *App) handlePopupClick(id int) {
	switch id {
	case idPopAnswer:
		a.mu.Lock()
		call := a.callInfo
		a.mu.Unlock()
		isVoip := call.AppName != "" && call.AppName != "Phone"
		if isVoip && strings.Contains(strings.ToLower(call.AppName), "whatsapp") {
			if !bringWhatsAppToFront() {
				a.postLog(openWhatsAppDesktop())
			} else {
				a.postLog("WhatsApp opened — talk with PC mic!")
			}
		} else if isVoip {
			bringScrcpyToFront()
			a.postLog("Phone screen opened — answer call.")
		} else {
			a.sendKeyAsync("5")
			bringScrcpyToFront()
			a.postLog("Call answered on phone (talk on phone).")
		}
		a.hideCallPopup()
	case idPopMute:
		stopRingSound()
		a.sendKeyAsync("25") // Silence ringtone on phone without hanging up
		a.popMuted = true
		if it := a.findItem(a.popItems, idPopMute); it != nil {
			it.label = "Muted"
		}
		a.postLog("Muted on BOTH PC & phone (call still ringing).")
	case idPopReject:
		a.mu.Lock()
		call := a.callInfo
		a.mu.Unlock()
		a.sendKeyAsync("6")
		if call.AppName != "" && call.AppName != "Phone" {
			bringScrcpyToFront()
			a.postLog("Cancel sent to phone (tap Decline if still ringing).")
		} else {
			a.postLog("Call canceled on both PC & phone.")
		}
		a.hideCallPopup()
	}
}

// ---------- Background Workers ----------

func (a *App) doConnect() {
	a.mu.Lock()
	if a.busyConnect {
		a.mu.Unlock()
		return
	}
	a.busyConnect = true
	a.mu.Unlock()

	go func() {
		defer func() {
			a.mu.Lock()
			a.busyConnect = false
			a.mu.Unlock()
		}()

		tools := FindTools()
		a.mu.Lock()
		a.tools = tools
		cfg := a.cfg
		a.mu.Unlock()

		if tools.Scrcpy == "" || tools.Adb == "" {
			a.postLog("scrcpy/adb missing — click 'Install scrcpy / WhatsApp'!")
			_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppStatus, 0, 0)
			return
		}

		a.postLog("Connecting to Android phone (Wi-Fi / USB)...")
		maxAttempts := 1
		if a.autoConnect {
			maxAttempts = 4
		}
		var dev AdbDevice
		var ok bool
		var err error
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			dev, ok, err = resolveOrConnectDevice(tools.Adb, &cfg)
			if ok && err == nil {
				break
			}
			if attempt < maxAttempts {
				a.postLog(fmt.Sprintf("Waiting for phone on Wi-Fi (%d/%d)...", attempt, maxAttempts))
				time.Sleep(4 * time.Second)
			}
		}
		if !ok || err != nil {
			a.postLog(err.Error())
			_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppStatus, 0, 0)
			return
		}

		a.mu.Lock()
		a.cfg = cfg
		a.connected = true
		a.currentDev = dev
		a.mu.Unlock()
		_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppStatus, 0, 0)

		a.postLog("Starting Phone Screen (" + dev.Serial + ")...")
		if _, err := startScrcpy(tools.Scrcpy, dev.Serial, cfg); err != nil {
			a.postLog("scrcpy error: " + err.Error())
			return
		}
		if cfg.AutoLaunchWhatsApp {
			waMsg := openWhatsAppDesktop()
			a.postLog(waMsg)
			time.Sleep(1800 * time.Millisecond)
			a.postLog(arrangeUnifiedWorkspace(a.mainWnd))
			return
		}
		a.postLog("Connected! Ready for smooth control & call alerts.")
	}()
}

func (a *App) restartScrcpyIfOpen(doneMsg string) {
	a.mu.Lock()
	conn := a.connected
	dev := a.currentDev
	tools := a.tools
	cfg := a.cfg
	busy := a.busyConnect
	a.mu.Unlock()

	if !conn || busy || tools.Scrcpy == "" || dev.Serial == "" || findWindowByTitle("my android phone", "scrcpy") == 0 {
		a.postLog(doneMsg + " (Next Connect)")
		return
	}

	a.postLog("Applying change to Phone Screen...")
	go func() {
		a.mu.Lock()
		if a.busyConnect {
			a.mu.Unlock()
			return
		}
		a.busyConnect = true
		a.mu.Unlock()
		defer func() {
			a.mu.Lock()
			a.busyConnect = false
			a.mu.Unlock()
		}()
		if _, err := startScrcpy(tools.Scrcpy, dev.Serial, cfg); err != nil {
			a.postLog("Restart error: " + err.Error())
			return
		}
		a.postLog(doneMsg)
	}()
}

func (a *App) doInstallScrcpyOrWA() {
	a.mu.Lock()
	if a.busyInstall {
		a.mu.Unlock()
		return
	}
	tools := a.tools
	a.mu.Unlock()

	if tools.Scrcpy != "" && tools.Adb != "" {
		res := msgBox(a.mainWnd,
			"scrcpy & adb are already installed!\n\nClick YES to install/open WhatsApp Desktop (for WhatsApp calls with PC mic & speakers).\nClick NO to update/re-download latest scrcpy (5.0+ hardware decoding).",
			"Setup / Install",
			mbYesNo|mbIconQuestion,
		)
		a.mu.Lock()
		a.busyInstall = true
		a.mu.Unlock()
		go func() {
			defer func() {
				a.mu.Lock()
				a.busyInstall = false
				a.mu.Unlock()
			}()
			if res == idYes {
				a.postLog("Installing WhatsApp Desktop...")
				if err := installWhatsAppViaWinget(); err != nil {
					a.postLog("WhatsApp setup error: " + err.Error())
				} else {
					a.postLog("WhatsApp Desktop ready!")
				}
			} else {
				newTools, err := downloadAndInstallScrcpy(func(m string) { a.postLog(m) })
				if err != nil {
					a.postLog("Download error: " + err.Error())
				} else {
					a.mu.Lock()
					a.tools = newTools
					a.mu.Unlock()
					_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppToolsReady, 0, 0)
				}
			}
		}()
		return
	}

	a.mu.Lock()
	a.busyInstall = true
	a.mu.Unlock()
	go func() {
		defer func() {
			a.mu.Lock()
			a.busyInstall = false
			a.mu.Unlock()
		}()
		newTools, err := downloadAndInstallScrcpy(func(m string) { a.postLog(m) })
		if err != nil {
			a.postLog("Install failed: " + err.Error())
			return
		}
		a.mu.Lock()
		a.tools = newTools
		a.mu.Unlock()
		_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppToolsReady, 0, 0)
	}()
}

func (a *App) doCheckUpdate(silent bool) {
	a.mu.Lock()
	if a.busyUpdate {
		a.mu.Unlock()
		return
	}
	updateURL := strings.TrimSpace(a.cfg.UpdateURL)
	if updateURL == "" {
		a.mu.Unlock()
		return
	}
	a.busyUpdate = true
	a.mu.Unlock()

	if !silent {
		a.postLog("Checking GitHub for updates (v" + AppVersion + ")...")
	}
	go func() {
		defer func() {
			a.mu.Lock()
			a.busyUpdate = false
			a.mu.Unlock()
		}()
		manifest, hasNewer, err := checkForAppUpdate(updateURL)
		if err != nil {
			if !silent {
				a.postLog("Update check failed: " + err.Error())
			}
			return
		}
		if !hasNewer {
			if !silent {
				a.postLog("You are on the latest version (v" + AppVersion + ").")
			}
			return
		}
		if silent {
			a.postLog("Update v" + manifest.Version + " available! Click 'Check Update'.")
			return
		}

		body := "New version available: v" + manifest.Version + " (current: v" + AppVersion + ")\n"
		if manifest.Notes != "" {
			body += "\nWhat's new:\n" + manifest.Notes + "\n"
		}
		body += "\nDownload, install, and restart automatically now?"
		if msgBox(a.mainWnd, body, "Update Available", mbYesNo|mbIconQuestion) != idYes {
			a.postLog("Update v" + manifest.Version + " skipped.")
			return
		}
		if err := downloadAndApplySelfUpdate(manifest, func(m string) { a.postLog(m) }); err != nil {
			a.postLog("Update failed: " + err.Error())
			return
		}
		_, _, _ = procPostMessageW.Call(a.mainWnd, wmClose, 0, 0)
	}()
}

func (a *App) sendKeyAsync(code string) {
	a.mu.Lock()
	adb := a.tools.Adb
	conn := a.connected
	serial := a.currentDev.Serial
	a.mu.Unlock()
	if !conn || adb == "" {
		a.postLog("Connect your phone first.")
		return
	}
	go func() {
		_ = sendPhoneKey(adb, serial, code)
	}()
}

func (a *App) startPoller() {
	go func() {
		ticker := time.NewTicker(3000 * time.Millisecond)
		defer ticker.Stop()
		tick := 0
		for {
			select {
			case <-a.stopCh:
				return
			case <-ticker.C:
				tick++
				a.mu.Lock()
				tools := a.tools
				prevCall := a.lastCallState
				alertOn := a.cfg.EnableCallAlert
				prevDev := a.currentDev
				a.mu.Unlock()

				if tools.Adb == "" {
					continue
				}
				devs := getAdbDevices(tools.Adb)
				var online []AdbDevice
				for _, d := range devs {
					if d.State == "device" {
						online = append(online, d)
					}
				}
				if len(online) == 0 {
					a.mu.Lock()
					wasConn := a.connected
					a.connected = false
					a.hasBattery = false
					a.hasPing = false
					a.callInfo = CallInfo{State: 0, Label: "Idle"}
					a.lastCallState = 0
					a.mu.Unlock()
					if wasConn {
						_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppStatus, 0, 0)
					}
					if prevCall == 1 {
						_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppCallStop, 0, 0)
					}
					continue
				}

				dev := online[0]
				for _, d := range online {
					if d.Serial == prevDev.Serial {
						dev = d
						break
					}
				}

				a.mu.Lock()
				batt := a.battery
				hasBatt := a.hasBattery
				pingMs := a.pingMs
				hasPing := a.hasPing
				call := a.callInfo
				a.mu.Unlock()

				if !hasBatt || tick%20 == 0 || dev.Serial != prevDev.Serial {
					if b, ok := getPhoneBattery(tools.Adb, dev.Serial); ok {
						batt = b
						hasBatt = true
					}
				}
				if dev.IsWifi && (!hasPing || tick%5 == 0 || dev.Serial != prevDev.Serial) {
					if ms, ok := measureWifiPingMs(dev.Serial); ok {
						pingMs = ms
						hasPing = true
					}
				} else if !dev.IsWifi {
					hasPing = false
				}

				if alertOn {
					includeVoIP := (tick%2 == 0)
					call = getCombinedCallInfo(tools.Adb, dev.Serial, includeVoIP)
				} else {
					call = CallInfo{State: 0, Label: "Idle"}
				}

				a.mu.Lock()
				a.connected = true
				a.currentDev = dev
				a.battery = batt
				a.hasBattery = hasBatt
				a.pingMs = pingMs
				a.hasPing = hasPing
				a.callInfo = call
				a.lastCallState = call.State
				a.mu.Unlock()

				_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppStatus, 0, 0)
				if alertOn && call.State == 1 && prevCall != 1 {
					_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppCallStart, 0, 0)
				} else if call.State != 1 && prevCall == 1 {
					_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppCallStop, 0, 0)
				}
			}
		}
	}()
}

// ---------- Popup Control ----------

func (a *App) showCallPopup() {
	a.mu.Lock()
	call := a.callInfo
	playSound := a.cfg.PlayRingSoundOnPC
	bringFront := a.cfg.AutoBringToFrontOnCall
	a.mu.Unlock()

	isVoip := call.AppName != "" && call.AppName != "Phone"
	if bringFront {
		if isVoip && strings.Contains(strings.ToLower(call.AppName), "whatsapp") {
			if !bringWhatsAppToFront() {
				bringScrcpyToFront()
			}
		} else {
			bringScrcpyToFront()
		}
	}
	if a.callWnd == 0 {
		a.createCallPopup()
	}

	a.popMuted = false
	if it := a.findItem(a.popItems, idPopMute); it != nil {
		it.label = "Mute"
	}

	var wa rect
	_, _, _ = procSystemParamsInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	a.popX = wa.Right - a.popW - a.s(16)
	a.popYBase = wa.Bottom - a.popH - a.s(16)
	a.popOpen = true
	a.popTarget = 1.0
	a.popSlide = 0.01
	a.applyPopupSlide()
	_, _, _ = procShowWindow.Call(a.callWnd, swShow)
	_, _, _ = procUpdateWindow.Call(a.callWnd)

	if playSound {
		playRingSoundLoop()
	}
}

func (a *App) hideCallPopup() {
	stopRingSound()
	a.popOpen = false
	a.popTarget = 0.0
}

func (a *App) createCallPopup() {
	className := u16("AndroidBridgeCallPopupV2")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(a.callWndProc),
		HInstance:     a.hInstance,
		HbrBackground: a.brMainBG,
		LpszClassName: className,
	}
	wc.HCursor = a.hCursorA
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		wsExTopMost|wsExToolWindow|wsExLayered,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Incoming Call"))),
		wsPopup,
		0, 0, uintptr(a.popW), uintptr(a.popH),
		0, 0, a.hInstance, 0,
	)
	setDarkTitleBar(hwnd)
	_, _, _ = procSetLayeredWinAttr.Call(hwnd, 0, 0, lwaAlpha)
	a.callWnd = hwnd
}

// ---------- Native Pair Wi-Fi Dialog ----------

func (a *App) addDlgLabel(parent uintptr, text string, x, y, w, h int32, font uintptr) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(u16("STATIC"))), uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|ssLeft|ssNoPrefix,
		uintptr(a.s(x)), uintptr(a.s(y)), uintptr(a.s(w)), uintptr(a.s(h)),
		parent, 0, a.hInstance, 0,
	)
	_, _, _ = procSendMessageW.Call(hwnd, wmSetFont, font, 1)
	return hwnd
}

func (a *App) addDlgEdit(parent uintptr, id int, text string, x, y, w, h int32) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExClientEdge, uintptr(unsafe.Pointer(u16("EDIT"))), uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|wsTabStop|esAutoHScroll,
		uintptr(a.s(x)), uintptr(a.s(y)), uintptr(a.s(w)), uintptr(a.s(h)),
		parent, uintptr(id), a.hInstance, 0,
	)
	_, _, _ = procSendMessageW.Call(hwnd, wmSetFont, a.fNorm, 1)
	return hwnd
}

func (a *App) addDlgButton(parent uintptr, id int, text string, x, y, w, h int32, color, colorDown, border uint32, font uintptr) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(u16("BUTTON"))), uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|wsTabStop|bsOwnerDraw,
		uintptr(a.s(x)), uintptr(a.s(y)), uintptr(a.s(w)), uintptr(a.s(h)),
		parent, uintptr(id), a.hInstance, 0,
	)
	a.btns[hwnd] = btnStyle{Text: text, Color: color, ColorDown: colorDown, Font: font, Border: border}
	return hwnd
}

func getWindowText(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLenW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	_, _, _ = procGetWinTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return strings.TrimSpace(syscall.UTF16ToString(buf[:n]))
}

func setText(hwnd uintptr, text string) {
	if hwnd != 0 {
		_, _, _ = procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(u16(text))))
		_, _, _ = procInvalidateRect.Call(hwnd, 0, 1)
	}
}

func msgBox(hwnd uintptr, text, title string, flags uint32) int {
	r, _, _ := procMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), uintptr(flags))
	return int(r)
}

func (a *App) showPairDialog() {
	if a.pairWnd != 0 {
		_, _, _ = procShowWindow.Call(a.pairWnd, swShow)
		_, _, _ = procSetFgWin.Call(a.pairWnd)
		return
	}
	className := u16("AndroidBridgePairDlgV2")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(a.pairWndProc),
		HInstance:     a.hInstance,
		HIcon:         a.hIcon,
		HbrBackground: a.brMainBG,
		LpszClassName: className,
	}
	wc.HCursor = a.hCursorA
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	w, h := a.s(418), a.s(342)
	sw, _, _ := procGetSystemMetrics.Call(0)
	sh, _, _ := procGetSystemMetrics.Call(1)
	hwnd, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Pair Android over Wi-Fi (No Bluetooth)"))),
		wsOverlapped|wsCaption|wsSysMenu,
		uintptr((int32(sw)-w)/2), uintptr((int32(sh)-h)/2), uintptr(w), uintptr(h),
		a.mainWnd, 0, a.hInstance, 0,
	)
	setDarkTitleBar(hwnd)
	a.pairWnd = hwnd

	a.mu.Lock()
	defIP := "192.168.0.105:5555"
	if a.cfg.DeviceIP != "" {
		defIP = fmt.Sprintf("%s:%d", a.cfg.DeviceIP, a.cfg.DevicePort)
	}
	a.mu.Unlock()

	a.addDlgLabel(hwnd, "Option 1: Connect Fixed IP:Port", 20, 16, 350, 20, a.fBold)
	a.editConn = a.addDlgEdit(hwnd, idPairEditConn, defIP, 20, 40, 232, 28)
	a.addDlgButton(hwnd, idPairBtnConn, "Connect & Save", 262, 39, 120, 30, colBlueA.colorRef(), colBlueHovA.colorRef(), 0, a.fBtn)

	a.addDlgLabel(hwnd, "Option 2: Wireless Debugging Pair (Android 11+)", 20, 88, 360, 20, a.fBold)
	a.addDlgLabel(hwnd, "Phone -> Developer options -> Wireless debugging", 20, 110, 360, 18, a.fSmall)
	a.addDlgLabel(hwnd, "Pairing IP:Port:", 20, 136, 120, 20, a.fSmall)
	a.editPairA = a.addDlgEdit(hwnd, idPairEditAddr, "192.168.0.105:37123", 140, 133, 242, 26)
	a.addDlgLabel(hwnd, "6-Digit Code:", 20, 170, 120, 20, a.fSmall)
	a.editPairC = a.addDlgEdit(hwnd, idPairEditCode, "", 140, 167, 120, 26)
	a.addDlgButton(hwnd, idPairBtnPair, "Pair Device", 270, 166, 112, 28, colGreenA.colorRef(), colGreenB.colorRef(), 0, a.fBtn)

	a.lblPairMsg = a.addDlgLabel(hwnd, "Tip: Plug USB once & Connect to auto-switch to Wi-Fi.", 20, 212, 362, 38, a.fSmall)
	a.addDlgButton(hwnd, idPairBtnClose, "Close", 270, 256, 112, 30, colSlate.colorRef(), colSlateHov.colorRef(), colCardBorder.colorRef(), a.fNorm)
	_, _, _ = procShowWindow.Call(hwnd, swShow)
}

func (a *App) setPairMsg(msg string) {
	a.mu.Lock()
	a.pairMsg = msg
	a.mu.Unlock()
	if a.pairWnd != 0 {
		_, _, _ = procPostMessageW.Call(a.pairWnd, wmAppPairMsg, 0, 0)
	}
}

// ---------- Window Procedures ----------

func (a *App) mainWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1 // double-buffered, no flicker
	case wmPaint:
		a.paintMainCanvas()
		return 0
	case wmTimer:
		a.stepAnimations()
		_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
		if a.callWnd != 0 && (a.popOpen || a.popSlide > 0.01) {
			_, _, _ = procInvalidateRect.Call(a.callWnd, 0, 0)
		}
		return 0
	case wmMouseMove:
		if !a.tracking {
			tme := trackMouseEvent{CbSize: uint32(unsafe.Sizeof(trackMouseEvent{})), DwFlags: tmeLeave, HwndTrack: hwnd}
			_, _, _ = procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.tracking = true
		}
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		hit := 0
		for _, it := range a.items {
			if ptInRect(it.rc, x, y) {
				hit = it.id
				break
			}
		}
		a.hoverID = hit
		if hit != 0 {
			_, _, _ = procSetCursor.Call(a.hCursorH)
		} else {
			_, _, _ = procSetCursor.Call(a.hCursorA)
		}
		return 0
	case wmMouseLeave:
		a.tracking = false
		a.hoverID = 0
		return 0
	case wmLButtonDown:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		for _, it := range a.items {
			if ptInRect(it.rc, x, y) {
				a.pressID = it.id
				_, _, _ = procSetCapture.Call(hwnd)
				if it.kind == itemButton {
					a.ripples = append(a.ripples, ripple{rc: it.rc, radius: it.radius, cx: x, cy: y, progress: 0.05})
				}
				break
			}
		}
		return 0
	case wmLButtonUp:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		pid := a.pressID
		a.pressID = 0
		_, _, _ = procReleaseCapture.Call()
		if pid != 0 {
			if it := a.findItem(a.items, pid); it != nil && ptInRect(it.rc, x, y) {
				a.handleMainClick(pid)
			}
		}
		return 0
	case wmAppStatus, wmAppLog:
		_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmAppToolsReady:
		a.postLog("Ready! Plug USB once or click 'Pair Wi-Fi', then Connect.")
		_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmAppCallStart:
		a.showCallPopup()
		return 0
	case wmAppCallStop:
		a.hideCallPopup()
		return 0
	case wmDestroy:
		_, _, _ = procKillTimer.Call(hwnd, timerMainAnim)
		stopRingSound()
		close(a.stopCh)
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (a *App) callWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		a.paintCallPopup()
		return 0
	case wmMouseMove:
		if !a.popTrack {
			tme := trackMouseEvent{CbSize: uint32(unsafe.Sizeof(trackMouseEvent{})), DwFlags: tmeLeave, HwndTrack: hwnd}
			_, _, _ = procTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.popTrack = true
		}
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		hit := 0
		for _, it := range a.popItems {
			if ptInRect(it.rc, x, y) {
				hit = it.id
				break
			}
		}
		a.popHoverID = hit
		if hit != 0 {
			_, _, _ = procSetCursor.Call(a.hCursorH)
		} else {
			_, _, _ = procSetCursor.Call(a.hCursorA)
		}
		return 0
	case wmMouseLeave:
		a.popTrack = false
		a.popHoverID = 0
		return 0
	case wmLButtonDown:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		for _, it := range a.popItems {
			if ptInRect(it.rc, x, y) {
				a.popPressID = it.id
				_, _, _ = procSetCapture.Call(hwnd)
				a.popRipples = append(a.popRipples, ripple{rc: it.rc, radius: it.radius, cx: x, cy: y, progress: 0.05})
				break
			}
		}
		return 0
	case wmLButtonUp:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		pid := a.popPressID
		a.popPressID = 0
		_, _, _ = procReleaseCapture.Call()
		if pid != 0 {
			if it := a.findItem(a.popItems, pid); it != nil && ptInRect(it.rc, x, y) {
				a.handlePopupClick(pid)
			}
		}
		return 0
	case wmClose:
		a.hideCallPopup()
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (a *App) pairWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCtlColorStatic:
		_, _, _ = procSetBkMode.Call(wParam, transparentBk)
		_, _, _ = procSetTextColor.Call(wParam, uintptr(colSoft.colorRef()))
		return a.brMainBG
	case wmCtlColorEdit:
		_, _, _ = procSetBkColor.Call(wParam, uintptr(colInputBG.colorRef()))
		_, _, _ = procSetTextColor.Call(wParam, uintptr(colWhite.colorRef()))
		return a.brInputBG
	case wmDrawItem:
		dis := (*drawItemStruct)(unsafe.Pointer(lParam))
		if st, ok := a.btns[dis.HwndItem]; ok {
			bg := st.Color
			if (dis.ItemState & odsSelected) != 0 {
				bg = st.ColorDown
			}
			_, _, _ = procFillRect.Call(dis.HDC, uintptr(unsafe.Pointer(&dis.RcItem)), a.brMainBG)
			br, _, _ := procCreateSolidBrush.Call(uintptr(bg))
			pen, _, _ := procGetStockObject.Call(nullPen)
			if st.Border != 0 {
				pen, _, _ = procCreatePen.Call(psSolid, 1, uintptr(st.Border))
			}
			ob, _, _ := procSelectObject.Call(dis.HDC, br)
			op, _, _ := procSelectObject.Call(dis.HDC, pen)
			rad := a.s(8)
			_, _, _ = procRoundRect.Call(dis.HDC, uintptr(dis.RcItem.Left), uintptr(dis.RcItem.Top), uintptr(dis.RcItem.Right), uintptr(dis.RcItem.Bottom), uintptr(rad*2), uintptr(rad*2))
			_, _, _ = procSelectObject.Call(dis.HDC, ob)
			_, _, _ = procSelectObject.Call(dis.HDC, op)
			_, _, _ = procDeleteObject.Call(br)
			if st.Border != 0 {
				_, _, _ = procDeleteObject.Call(pen)
			}
			drawTextAt(dis.HDC, st.Text, dis.RcItem, st.Font, colWhite, dtCenter|dtVCenter|dtSingleLine)
		}
		return 1
	case wmAppPairMsg:
		a.mu.Lock()
		m := a.pairMsg
		a.mu.Unlock()
		setText(a.lblPairMsg, m)
		return 0
	case wmCommand:
		switch int(wParam & 0xFFFF) {
		case idPairBtnClose:
			_, _, _ = procShowWindow.Call(hwnd, swHide)
		case idPairBtnConn:
			raw := getWindowText(a.editConn)
			ip, port, ok := ParseIPPort(raw, 5555)
			if !ok {
				a.setPairMsg("Invalid IP:Port. Example: 192.168.0.105:5555")
				return 0
			}
			a.setPairMsg(fmt.Sprintf("Connecting to %s:%d...", ip, port))
			go func() {
				tools := FindTools()
				if tools.Adb == "" {
					a.setPairMsg("adb not found. Click 'Install scrcpy / WhatsApp' first.")
					return
				}
				target := fmt.Sprintf("%s:%d", ip, port)
				_, _, _ = runAdb(tools.Adb, 6*time.Second, "start-server")
				out, errOut, _ := runAdb(tools.Adb, 8*time.Second, "connect", target)
				if strings.Contains(out, "connected to") || strings.Contains(out, "already connected") {
					a.mu.Lock()
					a.tools = tools
					a.cfg.DeviceIP = ip
					a.cfg.DevicePort = port
					a.cfg.DeviceSerial = target
					a.cfg.PreferWifi = true
					cfg := a.cfg
					a.mu.Unlock()
					_ = SaveConfigToPath(ConfigFilePath(), cfg)
					a.setPairMsg("Connected & saved! Click 'Connect Phone Screen'.")
					a.postLog("Wi-Fi saved: " + target)
				} else {
					a.setPairMsg("Failed: " + out + " " + errOut)
				}
			}()
		case idPairBtnPair:
			addr := getWindowText(a.editPairA)
			code := getWindowText(a.editPairC)
			if addr == "" || code == "" {
				a.setPairMsg("Enter both Pairing IP:Port and 6-digit code.")
				return 0
			}
			a.setPairMsg("Pairing with " + addr + "...")
			go func() {
				tools := FindTools()
				if tools.Adb == "" {
					a.setPairMsg("adb not found. Click 'Install scrcpy / WhatsApp' first.")
					return
				}
				out, errOut, err := runAdb(tools.Adb, 10*time.Second, "pair", addr, code)
				if err != nil && !strings.Contains(strings.ToLower(out), "successfully") {
					a.setPairMsg("Pair failed: " + out + " " + errOut)
					return
				}
				a.setPairMsg("Paired! Now enter Connect IP:Port in Option 1 above.")
			}()
		}
		return 0
	case wmClose:
		_, _, _ = procShowWindow.Call(hwnd, swHide)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

// ---------- Entry Point ----------

func RunApp(autoConnect bool) {
	runtime.LockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	dpi := initDPIAwareness()
	app := &App{
		hInstance:   hInst,
		hIcon:       createAppIcon(),
		dpi:         dpi,
		btns:        make(map[uintptr]btnStyle),
		cfg:         LoadConfigFromPath(ConfigFilePath()),
		tools:       FindTools(),
		callInfo:    CallInfo{State: 0, Label: "Idle"},
		stopCh:      make(chan struct{}),
		autoConnect: autoConnect,
		lastFrame:   time.Now(),
	}
	app.hCursorA, _, _ = procLoadCursorW.Call(0, idcArrow)
	app.hCursorH, _, _ = procLoadCursorW.Call(0, idcHand)
	app.cw = app.s(434)
	app.ch = app.s(732)
	app.popW = app.s(404)
	app.popH = app.s(154)

	app.brMainBG, _, _ = procCreateSolidBrush.Call(uintptr(colBgTop.colorRef()))
	app.brInputBG, _, _ = procCreateSolidBrush.Call(uintptr(colInputBG.colorRef()))
	app.fTitle = app.makeFont(14, fwBold)
	app.fSub = app.makeFont(8, fwRegular)
	app.fBold = app.makeFont(10, fwBold)
	app.fBtn = app.makeFont(9, fwBold)
	app.fNorm = app.makeFont(9, fwSemiBold)
	app.fSmall = app.makeFont(8, fwSemiBold)
	app.fTiny = app.makeFont(7, fwSemiBold)
	app.fCallBig = app.makeFont(13, fwBold)

	app.initItems()
	if app.tools.Scrcpy == "" || app.tools.Adb == "" {
		app.logText = "First time? Click 'Install scrcpy / WhatsApp' to setup."
	} else {
		app.logText = "Ready! Click 'Connect Phone Screen' for 1-click launch."
	}

	className := u16("AndroidPCBridgeMainWndV2")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(app.mainWndProc),
		HInstance:     hInst,
		HIcon:         app.hIcon,
		HIconSm:       app.hIcon,
		HbrBackground: app.brMainBG,
		LpszClassName: className,
	}
	wc.HCursor = app.hCursorA
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	style := uint32(wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox)
	wr := rect{Left: 0, Top: 0, Right: app.cw, Bottom: app.ch}
	_, _, _ = procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), uintptr(style), 0, 0)
	winW := wr.Right - wr.Left
	winH := wr.Bottom - wr.Top

	sw, _, _ := procGetSystemMetrics.Call(0)
	sh, _, _ := procGetSystemMetrics.Call(1)
	x := (int32(sw) - winW) / 2
	y := (int32(sh) - winH) / 2

	hwnd, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Android-PC Bridge v"+AppVersion))),
		uintptr(style),
		uintptr(x), uintptr(y), uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	setDarkTitleBar(hwnd)
	app.mainWnd = hwnd

	// 16ms (~60 FPS) smooth double-buffered animation timer
	_, _, _ = procSetTimer.Call(hwnd, timerMainAnim, 16, 0)

	_, _, _ = procShowWindow.Call(hwnd, swShow)
	_, _, _ = procUpdateWindow.Call(hwnd)

	app.startPoller()
	if app.autoConnect {
		app.doConnect()
	}
	if app.cfg.AutoCheckUpdate && strings.TrimSpace(app.cfg.UpdateURL) != "" {
		go func() {
			time.Sleep(2500 * time.Millisecond)
			app.doCheckUpdate(true)
		}()
	}

	var m msgStruct
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
