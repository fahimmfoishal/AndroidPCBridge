//go:build windows

package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	wsOverlapped       = 0x00000000
	wsPopup            = 0x80000000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x00010000
	wsCaption          = 0x00C00000
	wsSysMenu          = 0x00080000
	wsMinimizeBox      = 0x00020000
	wsBorder           = 0x00800000
	wsExTopMost        = 0x00000008
	wsExToolWindow     = 0x00000080
	wsExClientEdge     = 0x00000200
	bsOwnerDraw        = 0x0000000B
	esAutoHScroll      = 0x0080
	ssLeft             = 0x0000
	ssNoPrefix         = 0x0080
	odsSelected        = 0x0001
	dtCenter           = 0x0001
	dtVCenter          = 0x0004
	dtSingleLine       = 0x0020
	dtLeft             = 0x0000
	dtEndEllipsis      = 0x00008000
	swHide             = 0
	swShow             = 5
	spiGetWorkArea     = 0x0030
	wmDestroy          = 0x0002
	wmClose            = 0x0010
	wmPaint            = 0x000F
	wmEraseBkgnd       = 0x0014
	wmDrawItem         = 0x002B
	wmSetFont          = 0x0030
	wmCommand          = 0x0111
	wmCtlColorStatic   = 0x0138
	wmCtlColorEdit     = 0x0133
	wmApp              = 0x8000
	wmAppStatus        = wmApp + 1
	wmAppLog           = wmApp + 2
	wmAppCallStart     = wmApp + 3
	wmAppCallStop      = wmApp + 4
	wmAppToolsReady    = wmApp + 5
	wmAppPairMsg       = wmApp + 6
	idcArrow           = 32512
	transparentBk      = 1
	nullPen            = 8
	psSolid            = 0
	mbOK               = 0x00000000
	mbYesNo            = 0x00000004
	mbIconInfo         = 0x00000040
	mbIconQuestion     = 0x00000020
	idYes              = 6
	dwmDarkMode        = 20
	dwmCornerPref      = 33
	dwmRound           = 2
	logPixelsX         = 88
	fwRegular          = 400
	fwSemiBold         = 600
	fwBold             = 700
	clearTypeQuality   = 5
	defaultCharSet     = 1
	outDefaultPrecis   = 0
	clipDefaultPrecis  = 0
	defaultPitch       = 0
	biRGB              = 0
	dibRGBColors       = 0
	colorCardBG        = 0x0031231D // BGR for #1D2331
	colorCardBorder    = 0x0048352B // BGR for #2B3548
	colorMainBG        = 0x001F1612 // BGR for #12161F
	colorInputBG       = 0x002B201A // BGR for #1A202B
	colorTextWhite     = 0x00FFFFFF
	colorTextMuted     = 0x00B8A394 // BGR for #94A3B8
	colorTextSoft      = 0x00E1D5CB // BGR for #CBD5E1
	colorGreenText     = 0x0099D334 // BGR for #34D399
	colorRedText       = 0x007171F8 // BGR for #F87171
	colorAmberText     = 0x0024BFFB // BGR for #FBBF24
	colorBlueText      = 0x00FAA560 // BGR for #60A5FA
	colorBtnBlue       = 0x00F6823B // BGR for #3B82F6
	colorBtnBlueDark   = 0x00D8631D // BGR for #1D63D8
	colorBtnWA         = 0x004AA316 // BGR for #16A34A
	colorBtnWADark     = 0x00388010 // BGR for #108038
	colorBtnGreen      = 0x0081B910 // BGR for #10B981
	colorBtnGreenDark  = 0x0065920C // BGR for #0C9265
	colorBtnRed        = 0x004444EF // BGR for #EF4444
	colorBtnRedDark    = 0x003131C7 // BGR for #C73131
	colorBtnSlate      = 0x00554133 // BGR for #334155
	colorBtnSlateDark  = 0x00423226 // BGR for #263242
	colorBtnCard       = 0x003F2D25 // BGR for #252D3F
	colorBtnCardDark   = 0x0030221C // BGR for #1C2230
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

	// Call popup button IDs
	idPopAnswer = 201
	idPopReject = 202
	idPopMute   = 203

	// Pair dialog IDs
	idPairEditConn = 301
	idPairBtnConn  = 302
	idPairEditAddr = 303
	idPairEditCode = 304
	idPairBtnPair  = 305
	idPairBtnClose = 306
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	dwmapi                  = syscall.NewLazyDLL("dwmapi.dll")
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
	procBeginPaint          = user32.NewProc("BeginPaint")
	procEndPaint            = user32.NewProc("EndPaint")
	procFillRect            = user32.NewProc("FillRect")
	procDrawTextW           = user32.NewProc("DrawTextW")
	procInvalidateRect      = user32.NewProc("InvalidateRect")
	procUpdateWindow        = user32.NewProc("UpdateWindow")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procSetWindowTextW      = user32.NewProc("SetWindowTextW")
	procGetWindowTextLenW   = user32.NewProc("GetWindowTextLengthW")
	procSystemParamsInfoW   = user32.NewProc("SystemParametersInfoW")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procMessageBoxW         = user32.NewProc("MessageBoxW")
	procSetDpiAwareCtx      = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetDpiAware         = user32.NewProc("SetProcessDPIAware")
	procGetDpiForWindow     = user32.NewProc("GetDpiForWindow")
	procGetDC               = user32.NewProc("GetDC")
	procReleaseDC           = user32.NewProc("ReleaseDC")
	procCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	procCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	procCreatePen           = gdi32.NewProc("CreatePen")
	procSelectObject        = gdi32.NewProc("SelectObject")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
	procRoundRect           = gdi32.NewProc("RoundRect")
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

type btnStyle struct {
	Text      string
	Color     uint32
	ColorDown uint32
	Font      uintptr
	Border    uint32
}

type App struct {
	hInstance uintptr
	hIcon     uintptr
	mainWnd   uintptr
	callWnd   uintptr
	pairWnd   uintptr

	dpi int32

	// Brushes & Fonts
	brMainBG  uintptr
	brCardBG  uintptr
	brInputBG uintptr
	fTitle    uintptr
	fSub      uintptr
	fBold     uintptr
	fNorm     uintptr
	fSmall    uintptr
	fCallBig  uintptr

	// Dynamic labels
	lblConn   uintptr
	lblDevice uintptr
	lblCall     uintptr
	lblLog      uintptr
	btnPerfMode uintptr

	// Call popup controls
	lblPopTitle uintptr
	lblPopNum   uintptr
	btnPopAns   uintptr
	btnPopRej   uintptr
	btnPopMute  uintptr

	// Pair dialog controls
	editConn   uintptr
	editPairA  uintptr
	editPairC  uintptr
	lblPairMsg uintptr

	// Owner-draw button configs
	btns map[uintptr]btnStyle
	chks map[uintptr]string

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
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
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

func (a *App) makeFont(pt int32, weight int32) uintptr {
	var lf logFontW
	lf.Height = -((pt * a.dpi) / 72)
	lf.Weight = weight
	lf.CharSet = defaultCharSet
	lf.OutPrecision = outDefaultPrecis
	lf.ClipPrecision = clipDefaultPrecis
	lf.Quality = clearTypeQuality
	lf.PitchAndFamily = defaultPitch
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
	bi.BmiHeader.BiHeight = -size // top-down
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
			// Rounded square background (blue->teal gradient)
			dx, dy := 0, 0
			r := 7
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
			// Simple phone + screen white glyph
			isPhoneFrame := (x >= 10 && x <= 21 && y >= 6 && y <= 25) &&
				!(x >= 12 && x <= 19 && y >= 9 && y <= 21)
			isSignal := (x >= 14 && x <= 17 && y >= 23 && y <= 23)
			if isPhoneFrame || isSignal {
				pixels[y*size+x] = 0xFFFFFFFF
			} else {
				red := uint32(28 + (y*18)/size)
				green := uint32(115 + (x*70)/size)
				blue := uint32(235 - (y*30)/size)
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

func (a *App) addLabel(parent uintptr, text string, x, y, w, h int32, font uintptr) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(u16("STATIC"))),
		uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|ssLeft|ssNoPrefix,
		uintptr(a.s(x)), uintptr(a.s(y)), uintptr(a.s(w)), uintptr(a.s(h)),
		parent, 0, a.hInstance, 0,
	)
	if font != 0 {
		_, _, _ = procSendMessageW.Call(hwnd, wmSetFont, font, 1)
	}
	return hwnd
}

func (a *App) addButton(parent uintptr, id int, text string, x, y, w, h int32, color, colorDown, border uint32, font uintptr) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|wsTabStop|bsOwnerDraw,
		uintptr(a.s(x)), uintptr(a.s(y)), uintptr(a.s(w)), uintptr(a.s(h)),
		parent, uintptr(id), a.hInstance, 0,
	)
	a.btns[hwnd] = btnStyle{Text: text, Color: color, ColorDown: colorDown, Font: font, Border: border}
	return hwnd
}

func (a *App) addCheckbox(parent uintptr, id int, text string, x, y, w, h int32) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(u16("BUTTON"))),
		uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|wsTabStop|bsOwnerDraw,
		uintptr(a.s(x)), uintptr(a.s(y)), uintptr(a.s(w)), uintptr(a.s(h)),
		parent, uintptr(id), a.hInstance, 0,
	)
	a.chks[hwnd] = text
	return hwnd
}

func (a *App) addEdit(parent uintptr, id int, text string, x, y, w, h int32) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExClientEdge,
		uintptr(unsafe.Pointer(u16("EDIT"))),
		uintptr(unsafe.Pointer(u16(text))),
		wsChild|wsVisible|wsTabStop|esAutoHScroll,
		uintptr(a.s(x)), uintptr(a.s(y)), uintptr(a.s(w)), uintptr(a.s(h)),
		parent, uintptr(id), a.hInstance, 0,
	)
	_, _, _ = procSendMessageW.Call(hwnd, wmSetFont, a.fNorm, 1)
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

func (a *App) drawOwnerItem(dis *drawItemStruct) {
	if st, ok := a.btns[dis.HwndItem]; ok {
		bg := st.Color
		if (dis.ItemState & odsSelected) != 0 {
			bg = st.ColorDown
		}
		// Paint surrounding parent bg first so rounded corners look clean
		parentBG := a.brMainBG
		if dis.CtlID == idPopAnswer || dis.CtlID == idPopReject || dis.CtlID == idPopMute {
			parentBG = a.brCardBG
		}
		_, _, _ = procFillRect.Call(dis.HDC, uintptr(unsafe.Pointer(&dis.RcItem)), parentBG)

		br, _, _ := procCreateSolidBrush.Call(uintptr(bg))
		var pen uintptr
		if st.Border != 0 {
			pen, _, _ = procCreatePen.Call(psSolid, 1, uintptr(st.Border))
		} else {
			pen, _, _ = procGetStockObject.Call(nullPen)
		}
		oldBr, _, _ := procSelectObject.Call(dis.HDC, br)
		oldPen, _, _ := procSelectObject.Call(dis.HDC, pen)
		rad := a.s(10)
		_, _, _ = procRoundRect.Call(
			dis.HDC,
			uintptr(dis.RcItem.Left), uintptr(dis.RcItem.Top),
			uintptr(dis.RcItem.Right), uintptr(dis.RcItem.Bottom),
			uintptr(rad), uintptr(rad),
		)
		_, _, _ = procSelectObject.Call(dis.HDC, oldBr)
		_, _, _ = procSelectObject.Call(dis.HDC, oldPen)
		_, _, _ = procDeleteObject.Call(br)
		if st.Border != 0 {
			_, _, _ = procDeleteObject.Call(pen)
		}

		oldF, _, _ := procSelectObject.Call(dis.HDC, st.Font)
		_, _, _ = procSetBkMode.Call(dis.HDC, transparentBk)
		_, _, _ = procSetTextColor.Call(dis.HDC, colorTextWhite)
		rc := dis.RcItem
		_, _, _ = procDrawTextW.Call(
			dis.HDC,
			uintptr(unsafe.Pointer(u16(st.Text))),
			^uintptr(0),
			uintptr(unsafe.Pointer(&rc)),
			dtCenter|dtVCenter|dtSingleLine,
		)
		_, _, _ = procSelectObject.Call(dis.HDC, oldF)
		return
	}

	if label, ok := a.chks[dis.HwndItem]; ok {
		checked := a.isChecked(int(dis.CtlID))
		_, _, _ = procFillRect.Call(dis.HDC, uintptr(unsafe.Pointer(&dis.RcItem)), a.brMainBG)
		box := a.s(16)
		midY := (dis.RcItem.Top + dis.RcItem.Bottom) / 2
		top := midY - box/2
		left := dis.RcItem.Left + a.s(2)

		var fillColor, borderColor uint32
		if checked {
			fillColor = colorBtnBlue
			borderColor = colorBtnBlue
		} else {
			fillColor = colorInputBG
			borderColor = colorCardBorder
		}
		br, _, _ := procCreateSolidBrush.Call(uintptr(fillColor))
		pen, _, _ := procCreatePen.Call(psSolid, 1, uintptr(borderColor))
		oldBr, _, _ := procSelectObject.Call(dis.HDC, br)
		oldPen, _, _ := procSelectObject.Call(dis.HDC, pen)
		_, _, _ = procRoundRect.Call(dis.HDC, uintptr(left), uintptr(top), uintptr(left+box), uintptr(top+box), uintptr(a.s(4)), uintptr(a.s(4)))
		_, _, _ = procSelectObject.Call(dis.HDC, oldBr)
		_, _, _ = procSelectObject.Call(dis.HDC, oldPen)
		_, _, _ = procDeleteObject.Call(br)
		_, _, _ = procDeleteObject.Call(pen)

		if checked {
			wPen, _, _ := procCreatePen.Call(psSolid, uintptr(maxInt32(2, a.s(2))), colorTextWhite)
			op, _, _ := procSelectObject.Call(dis.HDC, wPen)
			_, _, _ = procMoveToEx.Call(dis.HDC, uintptr(left+a.s(4)), uintptr(top+a.s(8)), 0)
			_, _, _ = procLineTo.Call(dis.HDC, uintptr(left+a.s(7)), uintptr(top+a.s(11)))
			_, _, _ = procLineTo.Call(dis.HDC, uintptr(left+a.s(12)), uintptr(top+a.s(5)))
			_, _, _ = procSelectObject.Call(dis.HDC, op)
			_, _, _ = procDeleteObject.Call(wPen)
		}

		oldF, _, _ := procSelectObject.Call(dis.HDC, a.fSmall)
		_, _, _ = procSetBkMode.Call(dis.HDC, transparentBk)
		_, _, _ = procSetTextColor.Call(dis.HDC, colorTextSoft)
		rcText := rect{Left: left + box + a.s(8), Top: dis.RcItem.Top, Right: dis.RcItem.Right, Bottom: dis.RcItem.Bottom}
		_, _, _ = procDrawTextW.Call(dis.HDC, uintptr(unsafe.Pointer(u16(label))), ^uintptr(0), uintptr(unsafe.Pointer(&rcText)), dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
		_, _, _ = procSelectObject.Call(dis.HDC, oldF)
	}
}

func maxInt32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

func (a *App) postLog(msg string) {
	a.mu.Lock()
	a.logText = msg
	a.mu.Unlock()
	if a.mainWnd != 0 {
		_, _, _ = procPostMessageW.Call(a.mainWnd, wmAppLog, 0, 0)
	}
}

func (a *App) refreshLabels() {
	a.mu.Lock()
	tools := a.tools
	conn := a.connected
	dev := a.currentDev
	batt := a.battery
	hasBatt := a.hasBattery
	pingMs := a.pingMs
	hasPing := a.hasPing
	call := a.callInfo
	a.mu.Unlock()

	if tools.Scrcpy == "" || tools.Adb == "" {
		setText(a.lblConn, "Status: scrcpy/adb missing  (click Install)")
		setText(a.lblDevice, "Device: --   |   Battery: --")
		setText(a.lblCall, "Call State: --")
		return
	}
	if !conn {
		setText(a.lblConn, "Status: Disconnected")
		setText(a.lblDevice, "Device: --   |   Battery: --")
		setText(a.lblCall, "Call State: Idle")
		return
	}

	mode := "USB"
	if dev.IsWifi {
		mode = "Wi-Fi"
	}
	setText(a.lblConn, fmt.Sprintf("Status: Connected (%s)", mode))

	model := dev.Model
	if model == "" {
		model = dev.Serial
	}
	battTxt := "--"
	if hasBatt {
		battTxt = fmt.Sprintf("%d%%", batt)
	}
	if dev.IsWifi && hasPing {
		setText(a.lblDevice, fmt.Sprintf("%s  |  %s  |  Ping: %dms", model, battTxt, pingMs))
	} else {
		setText(a.lblDevice, fmt.Sprintf("Device: %s   |   Battery: %s", model, battTxt))
	}

	appTag := ""
	if call.AppName != "" {
		appTag = "[" + call.AppName + "] "
	}
	switch call.State {
	case 1:
		if call.Number != "" {
			setText(a.lblCall, "Call State: RINGING! "+appTag+call.Number)
		} else {
			setText(a.lblCall, "Call State: RINGING! "+appTag+"(check screen)")
		}
	case 2:
		if call.Number != "" {
			setText(a.lblCall, "Call State: In Call "+appTag+call.Number)
		} else {
			setText(a.lblCall, "Call State: In Call "+appTag)
		}
	default:
		setText(a.lblCall, "Call State: Idle")
	}
}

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
			a.postLog("scrcpy/adb not found. Click 'Install scrcpy / WA' to auto-setup!")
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

		a.postLog("Starting phone screen (" + dev.Serial + ")...")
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
		a.postLog("Connected! Ready for phone control & call alerts.")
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
		a.postLog(doneMsg + " (Takes effect next Connect.)")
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
			"scrcpy & adb are already installed!\n\nClick YES to install/open WhatsApp Desktop (for WhatsApp calls with PC mic & speakers).\nClick NO to update/re-download latest scrcpy.",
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
				a.postLog("Installing WhatsApp Desktop via Microsoft Store...")
				if err := installWhatsAppViaWinget(); err != nil {
					a.postLog("WhatsApp setup error: " + err.Error())
				} else {
					a.postLog("WhatsApp Desktop ready! Click 'Open WhatsApp Desktop'.")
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
		if !silent {
			_ = SaveConfigToPath(ConfigFilePath(), a.cfg)
			msgBox(a.mainWnd,
				"Current version: v"+AppVersion+"\n\nPhone sync is automatic (no phone APK needed — scrcpy-server updates automatically on connect).\n\nTo enable 1-click auto-updates for AndroidPCBridge.exe, set \"updateUrl\" in config.json beside this .exe to a version.json or GitHub Releases API URL.\n\nTo update scrcpy right now, click 'Install scrcpy / WhatsApp'.",
				"Check Update (v"+AppVersion+")",
				mbOK|mbIconInfo,
			)
			a.postLog("Running v" + AppVersion + " (set updateUrl in config.json for auto-updates).")
		}
		return
	}
	a.busyUpdate = true
	a.mu.Unlock()

	if !silent {
		a.postLog("Checking for updates (current v" + AppVersion + ")...")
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
		body += "\nDownload, install, and restart automatically now?\n(Phone server syncs automatically on next connect.)"
		if msgBox(a.mainWnd, body, "Update Available", mbYesNo|mbIconQuestion) != idYes {
			a.postLog("Update v" + manifest.Version + " skipped for now.")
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
		// 3s cadence prevents background dumpsys calls from stalling scrcpy's video encoder over Wi-Fi.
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
					// Run heavy notification check every 2nd tick (~6s) to eliminate periodic frame drops.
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

	titleTxt := "INCOMING PHONE CALL"
	if isVoip {
		titleTxt = "INCOMING " + strings.ToUpper(call.AppName) + " CALL"
	}
	setText(a.lblPopTitle, titleTxt)

	if st, ok := a.btns[a.btnPopAns]; ok {
		st.Text = "Receive Call"
		a.btns[a.btnPopAns] = st
		_, _, _ = procInvalidateRect.Call(a.btnPopAns, 0, 1)
	}
	if st, ok := a.btns[a.btnPopMute]; ok {
		st.Text = "Mute"
		a.btns[a.btnPopMute] = st
		_, _, _ = procInvalidateRect.Call(a.btnPopMute, 0, 1)
	}
	if st, ok := a.btns[a.btnPopRej]; ok {
		st.Text = "Cancel"
		a.btns[a.btnPopRej] = st
		_, _, _ = procInvalidateRect.Call(a.btnPopRej, 0, 1)
	}

	numTxt := call.Number
	if numTxt == "" {
		numTxt = "Check phone screen"
	}
	setText(a.lblPopNum, numTxt)

	var wa rect
	_, _, _ = procSystemParamsInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	pw := a.s(404)
	ph := a.s(150)
	x := wa.Right - pw - a.s(16)
	y := wa.Bottom - ph - a.s(16)
	const swpNoActivate = 0x0010
	procSetWinPos := user32.NewProc("SetWindowPos")
	_, _, _ = procSetWinPos.Call(a.callWnd, ^uintptr(0), uintptr(x), uintptr(y), uintptr(pw), uintptr(ph), swpNoActivate)
	_, _, _ = procShowWindow.Call(a.callWnd, swShow)
	_, _, _ = procUpdateWindow.Call(a.callWnd)

	if playSound {
		playRingSoundLoop()
	}
}

func (a *App) hideCallPopup() {
	stopRingSound()
	if a.callWnd != 0 {
		_, _, _ = procShowWindow.Call(a.callWnd, swHide)
	}
}

func (a *App) createCallPopup() {
	className := u16("AndroidBridgeCallPopup")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(a.callWndProc),
		HInstance:     a.hInstance,
		HbrBackground: a.brCardBG,
		LpszClassName: className,
	}
	wc.HCursor, _, _ = procLoadCursorW.Call(0, idcArrow)
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		wsExTopMost|wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Incoming Call"))),
		wsPopup|wsBorder,
		0, 0, uintptr(a.s(404)), uintptr(a.s(150)),
		0, 0, a.hInstance, 0,
	)
	setDarkTitleBar(hwnd)
	a.callWnd = hwnd
	a.lblPopTitle = a.addLabel(hwnd, "INCOMING PHONE CALL", 18, 14, 368, 22, a.fBold)
	a.lblPopNum = a.addLabel(hwnd, "Check phone screen", 18, 42, 368, 30, a.fCallBig)
	a.btnPopAns = a.addButton(hwnd, idPopAnswer, "Receive Call", 18, 88, 126, 40, colorBtnGreen, colorBtnGreenDark, 0, a.fBold)
	a.btnPopMute = a.addButton(hwnd, idPopMute, "Mute", 154, 88, 108, 40, colorBtnSlate, colorBtnSlateDark, 0, a.fBold)
	a.btnPopRej = a.addButton(hwnd, idPopReject, "Cancel", 272, 88, 114, 40, colorBtnRed, colorBtnRedDark, 0, a.fBold)
}

func (a *App) showPairDialog() {
	if a.pairWnd != 0 {
		_, _, _ = procShowWindow.Call(a.pairWnd, swShow)
		_, _, _ = procSetFgWin.Call(a.pairWnd)
		return
	}

	className := u16("AndroidBridgePairDlg")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(a.pairWndProc),
		HInstance:     a.hInstance,
		HIcon:         a.hIcon,
		HbrBackground: a.brMainBG,
		LpszClassName: className,
	}
	wc.HCursor, _, _ = procLoadCursorW.Call(0, idcArrow)
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	w, h := a.s(418), a.s(342)
	sw, _, _ := procGetSystemMetrics.Call(0)
	sh, _, _ := procGetSystemMetrics.Call(1)
	x := (int32(sw) - w) / 2
	y := (int32(sh) - h) / 2

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Pair Android over Wi-Fi (No Bluetooth)"))),
		wsOverlapped|wsCaption|wsSysMenu,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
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

	a.addLabel(hwnd, "Option 1: Connect Fixed IP:Port", 20, 16, 350, 20, a.fBold)
	a.editConn = a.addEdit(hwnd, idPairEditConn, defIP, 20, 40, 232, 28)
	a.addButton(hwnd, idPairBtnConn, "Connect & Save", 262, 39, 120, 30, colorBtnBlue, colorBtnBlueDark, 0, a.fBold)

	a.addLabel(hwnd, "Option 2: Wireless Debugging Pair (Android 11+)", 20, 88, 360, 20, a.fBold)
	a.addLabel(hwnd, "Phone -> Developer options -> Wireless debugging", 20, 110, 360, 18, a.fSmall)
	a.addLabel(hwnd, "Pairing IP:Port:", 20, 136, 120, 20, a.fSmall)
	a.editPairA = a.addEdit(hwnd, idPairEditAddr, "192.168.0.105:37123", 140, 133, 242, 26)
	a.addLabel(hwnd, "6-Digit Code:", 20, 170, 120, 20, a.fSmall)
	a.editPairC = a.addEdit(hwnd, idPairEditCode, "", 140, 167, 120, 26)
	a.addButton(hwnd, idPairBtnPair, "Pair Device", 270, 166, 112, 28, colorBtnGreen, colorBtnGreenDark, 0, a.fBold)

	a.lblPairMsg = a.addLabel(hwnd, "Tip: Plug USB once & click Connect to auto-switch to Wi-Fi.", 20, 212, 362, 38, a.fSmall)
	a.addButton(hwnd, idPairBtnClose, "Close", 270, 256, 112, 30, colorBtnSlate, colorBtnSlateDark, 0, a.fNorm)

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

func (a *App) callWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCtlColorStatic:
		_, _, _ = procSetBkMode.Call(wParam, transparentBk)
		if lParam == a.lblPopNum {
			_, _, _ = procSetTextColor.Call(wParam, colorTextWhite)
		} else {
			_, _, _ = procSetTextColor.Call(wParam, colorGreenText)
		}
		return a.brCardBG
	case wmDrawItem:
		a.drawOwnerItem((*drawItemStruct)(unsafe.Pointer(lParam)))
		return 1
	case wmCommand:
		switch int(wParam & 0xFFFF) {
		case idPopAnswer:
			a.mu.Lock()
			call := a.callInfo
			a.mu.Unlock()
			isVoip := call.AppName != "" && call.AppName != "Phone"
			if isVoip && strings.Contains(strings.ToLower(call.AppName), "whatsapp") {
				if !bringWhatsAppToFront() {
					msg := openWhatsAppDesktop()
					a.postLog(msg)
				} else {
					a.postLog("WhatsApp brought to front — receive call with PC mic!")
				}
			} else if isVoip {
				bringScrcpyToFront()
				a.postLog("Phone screen opened — answer call on your phone.")
			} else {
				a.sendKeyAsync("5")
				bringScrcpyToFront()
				a.postLog("Call answered on phone (no Bluetooth: talk on phone).")
			}
			a.hideCallPopup()
		case idPopMute:
			// Silence ringtone on PC and phone WITHOUT declining or hanging up.
			stopRingSound()
			a.sendKeyAsync("25") // KEYCODE_VOLUME_DOWN silences incoming ring on Android
			setText(a.lblPopTitle, "MUTED — CALL STILL RINGING")
			if st, ok := a.btns[a.btnPopMute]; ok {
				st.Text = "Muted"
				a.btns[a.btnPopMute] = st
				_, _, _ = procInvalidateRect.Call(a.btnPopMute, 0, 1)
			}
			a.postLog("Ringtone muted on both PC & phone (call still ringing).")
		case idPopReject:
			a.mu.Lock()
			call := a.callInfo
			a.mu.Unlock()
			// Cancel on both PC and phone.
			a.sendKeyAsync("6") // KEYCODE_ENDCALL
			if call.AppName != "" && call.AppName != "Phone" {
				bringScrcpyToFront()
				a.postLog("Cancel sent to phone (tap Decline on screen if app stays ringing).")
			} else {
				a.postLog("Call canceled on both PC & phone.")
			}
			a.hideCallPopup()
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
		_, _, _ = procSetTextColor.Call(wParam, colorTextSoft)
		return a.brMainBG
	case wmCtlColorEdit:
		_, _, _ = procSetBkColor.Call(wParam, colorInputBG)
		_, _, _ = procSetTextColor.Call(wParam, colorTextWhite)
		return a.brInputBG
	case wmDrawItem:
		a.drawOwnerItem((*drawItemStruct)(unsafe.Pointer(lParam)))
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
					a.setPairMsg("adb not found. Click 'Install scrcpy / WA' first.")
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
					a.setPairMsg("adb not found. Click 'Install scrcpy / WA' first.")
					return
				}
				out, errOut, err := runAdb(tools.Adb, 10*time.Second, "pair", addr, code)
				if err != nil && !strings.Contains(strings.ToLower(out), "successfully") {
					a.setPairMsg("Pair failed: " + out + " " + errOut)
					return
				}
				a.setPairMsg("Paired! Now enter the Connect IP:Port in Option 1 above.")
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

func (a *App) paintMain(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	// Status card panel
	cardRC := rect{Left: a.s(20), Top: a.s(76), Right: a.s(414), Bottom: a.s(168)}
	br, _, _ := procCreateSolidBrush.Call(colorCardBG)
	pen, _, _ := procCreatePen.Call(psSolid, 1, colorCardBorder)
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	rad := a.s(12)
	_, _, _ = procRoundRect.Call(hdc, uintptr(cardRC.Left), uintptr(cardRC.Top), uintptr(cardRC.Right), uintptr(cardRC.Bottom), uintptr(rad), uintptr(rad))
	_, _, _ = procSelectObject.Call(hdc, oldBr)
	_, _, _ = procSelectObject.Call(hdc, oldPen)
	_, _, _ = procDeleteObject.Call(br)
	_, _, _ = procDeleteObject.Call(pen)

	_, _, _ = procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func (a *App) mainWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmPaint:
		a.paintMain(hwnd)
		return 0
	case wmCtlColorStatic:
		_, _, _ = procSetBkMode.Call(wParam, transparentBk)
		switch lParam {
		case a.lblConn:
			a.mu.Lock()
			conn := a.connected
			missing := a.tools.Scrcpy == "" || a.tools.Adb == ""
			a.mu.Unlock()
			if missing {
				_, _, _ = procSetTextColor.Call(wParam, colorAmberText)
			} else if conn {
				_, _, _ = procSetTextColor.Call(wParam, colorGreenText)
			} else {
				_, _, _ = procSetTextColor.Call(wParam, colorRedText)
			}
			return a.brCardBG
		case a.lblDevice:
			_, _, _ = procSetTextColor.Call(wParam, colorTextSoft)
			return a.brCardBG
		case a.lblCall:
			a.mu.Lock()
			st := a.callInfo.State
			a.mu.Unlock()
			if st == 1 {
				_, _, _ = procSetTextColor.Call(wParam, colorGreenText)
			} else if st == 2 {
				_, _, _ = procSetTextColor.Call(wParam, colorBlueText)
			} else {
				_, _, _ = procSetTextColor.Call(wParam, colorTextMuted)
			}
			return a.brCardBG
		case a.lblLog:
			_, _, _ = procSetTextColor.Call(wParam, colorTextMuted)
			return a.brMainBG
		default:
			_, _, _ = procSetTextColor.Call(wParam, colorTextWhite)
			return a.brMainBG
		}
	case wmDrawItem:
		a.drawOwnerItem((*drawItemStruct)(unsafe.Pointer(lParam)))
		return 1
	case wmAppStatus:
		a.refreshLabels()
		return 0
	case wmAppToolsReady:
		a.refreshLabels()
		a.postLog("Ready! Plug USB once or click 'Pair Wi-Fi', then Connect.")
		return 0
	case wmAppLog:
		a.mu.Lock()
		t := a.logText
		a.mu.Unlock()
		setText(a.lblLog, t)
		return 0
	case wmAppCallStart:
		a.showCallPopup()
		return 0
	case wmAppCallStop:
		a.hideCallPopup()
		return 0
	case wmCommand:
		id := int(wParam & 0xFFFF)
		switch id {
		case idBtnConnect:
			a.doConnect()
		case idBtnWhatsApp:
			msg := openWhatsAppDesktop()
			a.postLog(msg)
		case idBtnArrange:
			msg := arrangeUnifiedWorkspace(a.mainWnd)
			a.postLog(msg)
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
			_, _, _ = procInvalidateRect.Call(lParam, 0, 1)
		case idChkScreenOff:
			a.mu.Lock()
			a.cfg.TurnScreenOff = !a.cfg.TurnScreenOff
			cfg := a.cfg
			a.mu.Unlock()
			_ = SaveConfigToPath(ConfigFilePath(), cfg)
			_, _, _ = procInvalidateRect.Call(lParam, 0, 1)
			a.restartScrcpyIfOpen("Screen-off setting applied!")
		case idChkAutoWA:
			a.mu.Lock()
			a.cfg.AutoLaunchWhatsApp = !a.cfg.AutoLaunchWhatsApp
			cfg := a.cfg
			a.mu.Unlock()
			_ = SaveConfigToPath(ConfigFilePath(), cfg)
			_, _, _ = procInvalidateRect.Call(lParam, 0, 1)
		case idChkPlayRing:
			a.mu.Lock()
			a.cfg.PlayRingSoundOnPC = !a.cfg.PlayRingSoundOnPC
			cfg := a.cfg
			a.mu.Unlock()
			_ = SaveConfigToPath(ConfigFilePath(), cfg)
			_, _, _ = procInvalidateRect.Call(lParam, 0, 1)
		case idChkAudio:
			a.mu.Lock()
			a.cfg.EnableAudio = !a.cfg.EnableAudio
			cfg := a.cfg
			a.mu.Unlock()
			_ = SaveConfigToPath(ConfigFilePath(), cfg)
			_, _, _ = procInvalidateRect.Call(lParam, 0, 1)
			if cfg.EnableAudio {
				a.restartScrcpyIfOpen("PC audio ON — phone videos/Reels play on PC!")
			} else {
				a.restartScrcpyIfOpen("PC audio OFF — phone videos/Reels stay on phone.")
			}
		case idChkUHID:
			a.mu.Lock()
			a.cfg.UseUHIDMouse = !a.cfg.UseUHIDMouse
			cfg := a.cfg
			a.mu.Unlock()
			_ = SaveConfigToPath(ConfigFilePath(), cfg)
			_, _, _ = procInvalidateRect.Call(lParam, 0, 1)
			a.restartScrcpyIfOpen("Mouse mode updated!")
		case idChkAutoBoot:
			a.mu.Lock()
			newVal := !a.cfg.StartWithWindows
			a.cfg.StartWithWindows = newVal
			cfg := a.cfg
			a.mu.Unlock()
			_ = SaveConfigToPath(ConfigFilePath(), cfg)
			_, _, _ = procInvalidateRect.Call(lParam, 0, 1)
			if err := setStartWithWindows(newVal); err != nil {
				a.postLog("Auto-start error: " + err.Error())
			} else if newVal {
				a.postLog("Auto-Connect ON! Will launch & connect when Windows starts.")
			} else {
				a.postLog("Auto-Connect on Windows boot turned OFF.")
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
			if st, ok := a.btns[a.btnPerfMode]; ok {
				st.Text = fmt.Sprintf("FPS Mode: %s (%dp / %s)", lbl, sz, br)
				a.btns[a.btnPerfMode] = st
				_, _, _ = procInvalidateRect.Call(a.btnPerfMode, 0, 1)
			}
			a.postLog("Mode: " + lbl + " — click Connect Phone Screen to apply!")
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
					a.postLog("Desktop shortcut created: " + p)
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
		return 0
	case wmDestroy:
		stopRingSound()
		close(a.stopCh)
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func RunApp(autoConnect bool) {
	runtime.LockOSThread()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	dpi := initDPIAwareness()
	app := &App{
		hInstance:   hInst,
		hIcon:       createAppIcon(),
		dpi:         dpi,
		btns:        make(map[uintptr]btnStyle),
		chks:        make(map[uintptr]string),
		cfg:         LoadConfigFromPath(ConfigFilePath()),
		tools:       FindTools(),
		callInfo:    CallInfo{State: 0, Label: "Idle"},
		stopCh:      make(chan struct{}),
		autoConnect: autoConnect,
	}

	app.brMainBG, _, _ = procCreateSolidBrush.Call(colorMainBG)
	app.brCardBG, _, _ = procCreateSolidBrush.Call(colorCardBG)
	app.brInputBG, _, _ = procCreateSolidBrush.Call(colorInputBG)
	app.fTitle = app.makeFont(16, fwBold)
	app.fSub = app.makeFont(8, fwRegular)
	app.fBold = app.makeFont(10, fwBold)
	app.fNorm = app.makeFont(9, fwSemiBold)
	app.fSmall = app.makeFont(8, fwRegular)
	app.fCallBig = app.makeFont(13, fwSemiBold)

	className := u16("AndroidPCBridgeMainWnd")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(app.mainWndProc),
		HInstance:     hInst,
		HIcon:         app.hIcon,
		HIconSm:       app.hIcon,
		HbrBackground: app.brMainBG,
		LpszClassName: className,
	}
	wc.HCursor, _, _ = procLoadCursorW.Call(0, idcArrow)
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	winW := app.s(450)
	winH := app.s(740)
	sw, _, _ := procGetSystemMetrics.Call(0)
	sh, _, _ := procGetSystemMetrics.Call(1)
	x := (int32(sw) - winW) / 2
	y := (int32(sh) - winH) / 2

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(u16("Android-PC Bridge (No Bluetooth)"))),
		wsOverlapped|wsCaption|wsSysMenu|wsMinimizeBox,
		uintptr(x), uintptr(y), uintptr(winW), uintptr(winH),
		0, 0, hInst, 0,
	)
	setDarkTitleBar(hwnd)
	app.mainWnd = hwnd

	// Header
	app.addLabel(hwnd, "Android-PC Bridge", 22, 16, 300, 30, app.fTitle)
	app.addLabel(hwnd, "v"+AppVersion+"  |  Wi-Fi / USB  |  SIM + WhatsApp Calls", 23, 47, 390, 18, app.fSub)

	// Status Card Labels (background drawn in WM_PAINT)
	app.lblConn = app.addLabel(hwnd, "Status: Disconnected", 36, 90, 362, 24, app.fBold)
	app.lblDevice = app.addLabel(hwnd, "Device: --   |   Battery: --", 36, 116, 362, 20, app.fNorm)
	app.lblCall = app.addLabel(hwnd, "Call State: Idle", 36, 139, 362, 20, app.fNorm)

	// Main Action Buttons
	app.addButton(hwnd, idBtnConnect, "Connect Phone Screen (Wi-Fi / USB)", 20, 182, 394, 44, colorBtnBlue, colorBtnBlueDark, 0, app.fBold)
	app.addButton(hwnd, idBtnWhatsApp, "Open WhatsApp Calls (Desktop / Web App)", 20, 234, 394, 40, colorBtnWA, colorBtnWADark, 0, app.fBold)

	// Quick Call Controls
	app.addLabel(hwnd, "Quick Phone & Call Controls", 22, 286, 260, 18, app.fSmall)
	app.addButton(hwnd, idBtnAnswer, "Answer Call", 20, 308, 192, 38, colorBtnGreen, colorBtnGreenDark, 0, app.fBold)
	app.addButton(hwnd, idBtnEnd, "End / Reject Call", 222, 308, 192, 38, colorBtnRed, colorBtnRedDark, 0, app.fBold)

	app.addButton(hwnd, idBtnBack, "Back", 20, 354, 92, 34, colorBtnSlate, colorBtnSlateDark, 0, app.fNorm)
	app.addButton(hwnd, idBtnHome, "Home", 121, 354, 92, 34, colorBtnSlate, colorBtnSlateDark, 0, app.fNorm)
	app.addButton(hwnd, idBtnVolDown, "Vol -", 222, 354, 92, 34, colorBtnSlate, colorBtnSlateDark, 0, app.fNorm)
	app.addButton(hwnd, idBtnVolUp, "Vol +", 322, 354, 92, 34, colorBtnSlate, colorBtnSlateDark, 0, app.fNorm)

	// Options (3x2 owner-drawn dark checkboxes)
	app.addCheckbox(hwnd, idChkCallAlert, "SIM + WhatsApp Call Alerts", 20, 400, 196, 24)
	app.addCheckbox(hwnd, idChkScreenOff, "Turn Phone Screen Off", 222, 400, 192, 24)
	app.addCheckbox(hwnd, idChkAutoWA, "Auto-open WhatsApp", 20, 426, 196, 24)
	app.addCheckbox(hwnd, idChkPlayRing, "Play Ring Sound on PC", 222, 426, 192, 24)
	app.addCheckbox(hwnd, idChkAudio, "Reels/Media Sound on PC", 20, 452, 196, 24)
	app.addCheckbox(hwnd, idChkUHID, "UHID Mouse Fix", 222, 452, 192, 24)
	app.addCheckbox(hwnd, idChkAutoBoot, "Start & Auto-Connect when PC turns on", 20, 478, 394, 24)

	// Performance / FPS preset cycle button
	sz0, br0, _, lbl0 := ResolvePerformancePreset(app.cfg.PerformanceMode)
	app.btnPerfMode = app.addButton(hwnd, idBtnPerfMode, fmt.Sprintf("FPS Mode: %s (%dp / %s)", lbl0, sz0, br0), 20, 510, 394, 32, colorBtnSlate, colorBtnSlateDark, colorCardBorder, app.fSmall)

	// Utility Buttons
	app.addButton(hwnd, idBtnPair, "Pair Wi-Fi (IP / Code)", 20, 550, 192, 32, colorBtnCard, colorBtnCardDark, colorCardBorder, app.fNorm)
	app.addButton(hwnd, idBtnInstall, "Install scrcpy / WhatsApp", 222, 550, 192, 32, colorBtnCard, colorBtnCardDark, colorCardBorder, app.fNorm)
	app.addButton(hwnd, idBtnShortcut, "Create Desktop Shortcut", 20, 588, 192, 30, colorBtnCard, colorBtnCardDark, colorCardBorder, app.fSmall)
	app.addButton(hwnd, idBtnDisconnect, "Disconnect Wi-Fi", 222, 588, 192, 30, colorBtnCard, colorBtnCardDark, colorCardBorder, app.fSmall)
	app.addButton(hwnd, idBtnArrange, "Arrange Unified View (Phone + WA)", 20, 624, 264, 32, colorBtnSlate, colorBtnSlateDark, colorCardBorder, app.fSmall)
	app.addButton(hwnd, idBtnUpdate, "Check Update", 294, 624, 120, 32, colorBtnCard, colorBtnCardDark, colorCardBorder, app.fSmall)

	// Footer log line
	app.lblLog = app.addLabel(hwnd, "Ready.", 22, 664, 392, 22, app.fSmall)

	app.refreshLabels()
	if app.tools.Scrcpy == "" || app.tools.Adb == "" {
		app.postLog("First time? Click 'Install scrcpy / WhatsApp' to download automatically.")
	} else {
		app.postLog("Ready! Click 'Connect Phone Screen' for 1-click Wi-Fi/USB launch.")
	}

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
