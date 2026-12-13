//go:build windows && (amd64 || arm64)

package main

import (
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The popup is a borderless top-most window painted with GDI. It lives on its
// own OS thread with its own message loop, separate from systray's.

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostMessage         = user32.NewProc("PostMessageW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pInvalidateRect      = user32.NewProc("InvalidateRect")
	pBeginPaint          = user32.NewProc("BeginPaint")
	pEndPaint            = user32.NewProc("EndPaint")
	pFillRect            = user32.NewProc("FillRect")
	pFrameRect           = user32.NewProc("FrameRect")
	pDrawText            = user32.NewProc("DrawTextW")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pMonitorFromPoint    = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pGetDpiForSystem     = user32.NewProc("GetDpiForSystem")

	pCreateFont       = gdi32.NewProc("CreateFontW")
	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pSetBkMode        = gdi32.NewProc("SetBkMode")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
)

const (
	wmPaint      = 0x000F
	wmEraseBkgnd = 0x0014
	wmActivate   = 0x0006
	wmKeyDown    = 0x0100
	wmLButtonUp  = 0x0202
	wmApp        = 0x8000
	wmToggle     = wmApp + 1
	wmRefresh    = wmApp + 2

	wsPopup        = 0x80000000
	wsBorder       = 0x00800000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	csDropShadow   = 0x00020000

	swHide         = 0
	swShow         = 5
	swpNoZOrder    = 0x0004
	swpNoActivate  = 0x0010
	vkEscape       = 0x1B
	idcArrow       = 32512
	transparentBk  = 1
	monitorNearest = 2

	dtCenter     = 0x0001
	dtRight      = 0x0002
	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtNoPrefix   = 0x0800

	// A click on the tray icon while the popup is open first deactivates (and
	// hides) it; ignore the toggle that follows so it does not reopen.
	reopenGuard = 400 * time.Millisecond
)

type point struct{ X, Y int32 }

type rect struct{ Left, Top, Right, Bottom int32 }

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type paintStruct struct {
	Hdc      uintptr
	Erase    int32
	Paint    rect
	Restore  int32
	IncUpd   int32
	Reserved [32]byte
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

type fontKey struct {
	size int
	bold bool
}

var (
	popupHwnd atomic.Uintptr
	dpi       = 96
	fonts     = map[fontKey]uintptr{} // only touched on the popup thread
	lastHide  time.Time               // only touched on the popup thread
)

func scale(n int) int32 { return int32((n*dpi + 48) / 96) }

func startPopup() {
	// Must happen before any window exists, including systray's.
	pSetProcessDPIAware.Call()
	if pGetDpiForSystem.Find() == nil {
		if d, _, _ := pGetDpiForSystem.Call(); d >= 96 {
			dpi = int(d)
		}
	}
	go popupLoop()
}

func togglePopup() {
	if h := popupHwnd.Load(); h != 0 {
		pPostMessage.Call(h, wmToggle, 0, 0)
	}
}

func refreshPopup() {
	if h := popupHwnd.Load(); h != 0 {
		pPostMessage.Call(h, wmRefresh, 0, 0)
	}
}

func popupLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	inst, _, _ := pGetModuleHandle.Call(0)
	cursor, _, _ := pLoadCursor.Call(0, idcArrow)
	className := windows.StringToUTF16Ptr("UMGymTrayPopup")
	wc := wndClassEx{
		Style:     csDropShadow,
		WndProc:   windows.NewCallback(popupProc),
		Instance:  inst,
		Cursor:    cursor,
		ClassName: className,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if atom, _, _ := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		return
	}
	hwnd, _, _ := pCreateWindowEx.Call(
		wsExTopmost|wsExToolWindow,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("澳大健身房"))),
		wsPopup|wsBorder,
		0, 0, uintptr(scale(popupW)), uintptr(scale(popupH)),
		0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	popupHwnd.Store(hwnd)

	var m winMsg
	for {
		ret, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func popupProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmToggle:
		if visible, _, _ := pIsWindowVisible.Call(hwnd); visible != 0 {
			hidePopup(hwnd)
		} else if time.Since(lastHide) > reopenGuard {
			showPopup(hwnd)
		}
		return 0
	case wmRefresh:
		pInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmActivate:
		if wParam&0xffff == 0 {
			hidePopup(hwnd)
		}
		return 0
	case wmKeyDown:
		if wParam == vkEscape {
			hidePopup(hwnd)
		}
		return 0
	case wmLButtonUp:
		hidePopup(hwnd)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		paintPopup(hwnd)
		return 0
	}
	ret, _, _ := pDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

func hidePopup(hwnd uintptr) {
	if visible, _, _ := pIsWindowVisible.Call(hwnd); visible != 0 {
		lastHide = time.Now()
		pShowWindow.Call(hwnd, swHide)
	}
}

// showPopup places the window next to the cursor (the tray icon that was just
// clicked), inside the work area of that monitor.
func showPopup(hwnd uintptr) {
	w, h := scale(popupW), scale(popupH)
	margin := scale(8)
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	x, y := pt.X-w/2, pt.Y-h-margin

	// POINT is passed by value: both fields share one 64-bit register.
	mon, _, _ := pMonitorFromPoint.Call(uintptr(uint32(pt.X))|uintptr(uint32(pt.Y))<<32, monitorNearest)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	if ok, _, _ := pGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi))); mon != 0 && ok != 0 {
		x = clamp(x, mi.Work.Left+margin, mi.Work.Right-w-margin)
		y = clamp(y, mi.Work.Top+margin, mi.Work.Bottom-h-margin)
	}
	pSetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoZOrder|swpNoActivate)
	pInvalidateRect.Call(hwnd, 0, 0)
	pShowWindow.Call(hwnd, swShow)
	pSetForegroundWindow.Call(hwnd)
}

func clamp(v, lo, hi int32) int32 {
	if v > hi {
		v = hi
	}
	if v < lo {
		v = lo
	}
	return v
}

func colorRef(c interface{ RGBA() (r, g, b, a uint32) }) uintptr {
	r, g, b, _ := c.RGBA()
	return uintptr(r>>8) | uintptr(g>>8)<<8 | uintptr(b>>8)<<16
}

func popupFont(size int, bold bool) uintptr {
	key := fontKey{size, bold}
	if f, ok := fonts[key]; ok {
		return f
	}
	weight := 400
	if bold {
		weight = 700
	}
	const defaultCharset, cleartype = 1, 5
	height := -int32(scale(size))
	f, _, _ := pCreateFont.Call(
		uintptr(height), 0, 0, 0, uintptr(weight), 0, 0, 0,
		defaultCharset, 0, 0, cleartype, 0,
		uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Microsoft JhengHei UI"))))
	fonts[key] = f
	return f
}

func paintPopup(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	pSetBkMode.Call(hdc, transparentBk)

	for _, op := range layoutPopup(snapshot()) {
		r := rect{scale(op.X), scale(op.Y), scale(op.X + op.W), scale(op.Y + op.H)}
		switch op.Kind {
		case opRect, opFrame:
			brush, _, _ := pCreateSolidBrush.Call(colorRef(op.Color))
			if op.Kind == opRect {
				pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), brush)
			} else {
				pFrameRect.Call(hdc, uintptr(unsafe.Pointer(&r)), brush)
			}
			pDeleteObject.Call(brush)
		case opText:
			format := uintptr(dtSingleLine | dtVCenter | dtNoPrefix)
			switch op.Align {
			case alignCenter:
				format |= dtCenter
			case alignRight:
				format |= dtRight
			}
			old, _, _ := pSelectObject.Call(hdc, popupFont(op.Size, op.Bold))
			pSetTextColor.Call(hdc, colorRef(op.Color))
			text := windows.StringToUTF16(op.Text)
			pDrawText.Call(hdc, uintptr(unsafe.Pointer(&text[0])), uintptr(len(text)-1), uintptr(unsafe.Pointer(&r)), format)
			pSelectObject.Call(hdc, old)
		}
	}
}
