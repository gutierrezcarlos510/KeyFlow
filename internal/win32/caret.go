//go:build windows

package win32

import (
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"golang.org/x/sys/windows"
)

var (
	user32Caret           = windows.NewLazySystemDLL("user32.dll")
	oleaut32Caret         = windows.NewLazySystemDLL("oleaut32.dll")
	procGetGUIThreadInfo  = user32Caret.NewProc("GetGUIThreadInfo")
	procClientToScreen    = user32Caret.NewProc("ClientToScreen")
	procGetCursorPos      = user32Caret.NewProc("GetCursorPos")
	procGetWindowRect     = user32Caret.NewProc("GetWindowRect")
	procMonitorFromPoint  = user32Caret.NewProc("MonitorFromPoint")
	procGetMonitorInfoW   = user32Caret.NewProc("GetMonitorInfoW")
	procSafeArrayAccess   = oleaut32Caret.NewProc("SafeArrayAccessData")
	procSafeArrayUnaccess = oleaut32Caret.NewProc("SafeArrayUnaccessData")
	procSafeArrayGetUB    = oleaut32Caret.NewProc("SafeArrayGetUBound")
	procSafeArrayGetLB    = oleaut32Caret.NewProc("SafeArrayGetLBound")
	procSafeArrayDestroy  = oleaut32Caret.NewProc("SafeArrayDestroy")
)

const (
	monitorDefaultToNearest = 2
	uiaTextPatternId        = 10014
	uiaTextPattern2Id       = 10024
)

var (
	clsidCUIAutomation         = ole.NewGUID("{ff48dba4-60ef-4201-aa87-54103eef594e}")
	iidIUIAutomation           = ole.NewGUID("{30cbe57d-d9d0-452a-ab13-7ac5ac4825ee}")
	iidIUIAutomationTextPat    = ole.NewGUID("{32eba289-3583-42c9-9c59-3b6d9a1e9b6a}")
	iidIUIAutomationTextPat2   = ole.NewGUID("{506a921a-fcc9-409f-b23b-37eb74106872}")
)

type winRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type winPoint struct {
	X int32
	Y int32
}

type guiThreadInfo struct {
	CbSize        uint32
	Flags         uint32
	HwndActive    uintptr
	HwndFocus     uintptr
	HwndCapture   uintptr
	HwndMenuOwner uintptr
	HwndMoveSize  uintptr
	HwndCaret     uintptr
	RcCaret       winRect
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor winRect
	RcWork    winRect
	DwFlags   uint32
}

// CaretPos describes the screen coordinates where the floating popup should anchor.
type CaretPos struct {
	X      int32  `json:"x"`
	Y      int32  `json:"y"`
	Height int32  `json:"height"`
	Method string `json:"method"` // "gui", "uia", "cursor"
}

var (
	uiaOnce sync.Once
	uiaReq  chan chan CaretPos
)

func initUIAWorker() {
	uiaReq = make(chan chan CaretPos, 4)
	go func() {
		if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
			// If COM is already initialized with another mode on this thread, continue best-effort.
		}
		var uia *ole.IUnknown
		unk, err := ole.CreateInstance(clsidCUIAutomation, iidIUIAutomation)
		if err == nil && unk != nil {
			uia = unk
		}
		for reply := range uiaReq {
			pos := CaretPos{}
			if uia != nil {
				pos = queryUIACaret(uia)
			}
			reply <- pos
		}
	}()
}

// GetCaretPosition attempts GetGUIThreadInfo first, then Windows UI Automation,
// and falls back to cursor coordinates.
func GetCaretPosition(info ActiveWindowInfo) CaretPos {
	if pos, ok := queryGUICaret(info.ThreadID); ok {
		return pos
	}

	uiaOnce.Do(initUIAWorker)
	reply := make(chan CaretPos, 1)
	select {
	case uiaReq <- reply:
		select {
		case pos := <-reply:
			if pos.Method == "uia" {
				return pos
			}
		case <-time.After(45 * time.Millisecond):
		}
	default:
	}

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if pt.X == 0 && pt.Y == 0 && info.HWND != 0 {
		var r winRect
		procGetWindowRect.Call(info.HWND, uintptr(unsafe.Pointer(&r)))
		pt.X = r.Left + 40
		pt.Y = r.Top + 80
	}
	return CaretPos{
		X:      pt.X,
		Y:      pt.Y + 18,
		Height: 18,
		Method: "cursor",
	}
}

func queryGUICaret(threadID uint32) (CaretPos, bool) {
	var gti guiThreadInfo
	gti.CbSize = uint32(unsafe.Sizeof(gti))
	ok, _, _ := procGetGUIThreadInfo.Call(uintptr(threadID), uintptr(unsafe.Pointer(&gti)))
	if ok == 0 || gti.HwndCaret == 0 {
		return CaretPos{}, false
	}
	if gti.RcCaret.Left == 0 && gti.RcCaret.Top == 0 && gti.RcCaret.Right == 0 && gti.RcCaret.Bottom == 0 {
		return CaretPos{}, false
	}

	pt := winPoint{X: gti.RcCaret.Left, Y: gti.RcCaret.Bottom}
	procClientToScreen.Call(gti.HwndCaret, uintptr(unsafe.Pointer(&pt)))
	h := gti.RcCaret.Bottom - gti.RcCaret.Top
	if h <= 0 {
		h = 18
	}
	return CaretPos{
		X:      pt.X,
		Y:      pt.Y + 2,
		Height: h,
		Method: "gui",
	}, true
}

func queryUIACaret(uia *ole.IUnknown) CaretPos {
	var focused *ole.IUnknown
	// IUIAutomation::GetFocusedElement (vtable slot 8)
	hr, _, _ := syscall.SyscallN(
		comVtbl(uia, 8),
		uintptr(unsafe.Pointer(uia)),
		uintptr(unsafe.Pointer(&focused)),
	)
	if hr != 0 || focused == nil {
		return CaretPos{}
	}
	defer focused.Release()

	// Try TextPattern2::GetCaretRange first.
	var pat2 *ole.IUnknown
	// IUIAutomationElement::GetCurrentPatternAs (vtable slot 14)
	hr, _, _ = syscall.SyscallN(
		comVtbl(focused, 14),
		uintptr(unsafe.Pointer(focused)),
		uintptr(uiaTextPattern2Id),
		uintptr(unsafe.Pointer(iidIUIAutomationTextPat2)),
		uintptr(unsafe.Pointer(&pat2)),
	)
	if hr == 0 && pat2 != nil {
		defer pat2.Release()
		var isActive int32
		var rng *ole.IUnknown
		// IUIAutomationTextPattern2::GetCaretRange (vtable slot 10)
		hr, _, _ = syscall.SyscallN(
			comVtbl(pat2, 10),
			uintptr(unsafe.Pointer(pat2)),
			uintptr(unsafe.Pointer(&isActive)),
			uintptr(unsafe.Pointer(&rng)),
		)
		if hr == 0 && rng != nil {
			defer rng.Release()
			if pos, ok := boundingRectFromRange(rng); ok {
				return pos
			}
		}
	}

	// Fallback to TextPattern::GetSelection.
	var pat *ole.IUnknown
	hr, _, _ = syscall.SyscallN(
		comVtbl(focused, 14),
		uintptr(unsafe.Pointer(focused)),
		uintptr(uiaTextPatternId),
		uintptr(unsafe.Pointer(iidIUIAutomationTextPat)),
		uintptr(unsafe.Pointer(&pat)),
	)
	if hr == 0 && pat != nil {
		defer pat.Release()
		var arr *ole.IUnknown
		// IUIAutomationTextPattern::GetSelection (vtable slot 5)
		hr, _, _ = syscall.SyscallN(
			comVtbl(pat, 5),
			uintptr(unsafe.Pointer(pat)),
			uintptr(unsafe.Pointer(&arr)),
		)
		if hr == 0 && arr != nil {
			defer arr.Release()
			var count int32
			// IUIAutomationTextRangeArray::get_Length (vtable slot 3)
			hr, _, _ = syscall.SyscallN(comVtbl(arr, 3), uintptr(unsafe.Pointer(arr)), uintptr(unsafe.Pointer(&count)))
			if hr == 0 && count > 0 {
				var rng *ole.IUnknown
				// IUIAutomationTextRangeArray::GetElement (vtable slot 4)
				hr, _, _ = syscall.SyscallN(comVtbl(arr, 4), uintptr(unsafe.Pointer(arr)), 0, uintptr(unsafe.Pointer(&rng)))
				if hr == 0 && rng != nil {
					defer rng.Release()
					if pos, ok := boundingRectFromRange(rng); ok {
						return pos
					}
				}
			}
		}
	}

	return CaretPos{}
}

func boundingRectFromRange(rng *ole.IUnknown) (CaretPos, bool) {
	var psa uintptr
	// IUIAutomationTextRange::GetBoundingRectangles (vtable slot 10)
	hr, _, _ := syscall.SyscallN(
		comVtbl(rng, 10),
		uintptr(unsafe.Pointer(rng)),
		uintptr(unsafe.Pointer(&psa)),
	)
	if hr != 0 || psa == 0 {
		return CaretPos{}, false
	}
	defer procSafeArrayDestroy.Call(psa)

	var lbound, ubound int32
	procSafeArrayGetLB.Call(psa, 1, uintptr(unsafe.Pointer(&lbound)))
	procSafeArrayGetUB.Call(psa, 1, uintptr(unsafe.Pointer(&ubound)))
	count := ubound - lbound + 1
	if count < 4 {
		return CaretPos{}, false
	}

	var dataPtr unsafe.Pointer
	r, _, _ := procSafeArrayAccess.Call(psa, uintptr(unsafe.Pointer(&dataPtr)))
	if r != 0 || dataPtr == nil {
		return CaretPos{}, false
	}
	defer procSafeArrayUnaccess.Call(psa)

	vals := unsafe.Slice((*float64)(dataPtr), count)
	left := int32(vals[0])
	top := int32(vals[1])
	height := int32(vals[3])
	if height <= 0 {
		height = 18
	}
	if left == 0 && top == 0 {
		return CaretPos{}, false
	}
	return CaretPos{
		X:      left,
		Y:      top + height + 2,
		Height: height,
		Method: "uia",
	}, true
}

func comVtbl(unk *ole.IUnknown, index int) uintptr {
	vtbl := *(*[64]uintptr)(unsafe.Pointer(unk.RawVTable))
	return vtbl[index]
}

// ClampToMonitor ensures a popup of size (w, h) anchored near caret remains on-screen.
func ClampToMonitor(pos CaretPos, width, height int32) (int32, int32) {
	ptPacked := uintptr(uint32(pos.X)) | (uintptr(uint32(pos.Y)) << 32)
	hMon, _, _ := procMonitorFromPoint.Call(ptPacked, monitorDefaultToNearest)
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if hMon == 0 {
		return pos.X, pos.Y
	}
	ok, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return pos.X, pos.Y
	}

	work := mi.RcWork
	x := pos.X
	y := pos.Y

	if x+width > work.Right {
		x = work.Right - width - 6
	}
	if x < work.Left {
		x = work.Left + 6
	}
	if y+height > work.Bottom {
		// Flip above the caret line when near bottom edge of screen.
		above := pos.Y - pos.Height - height - 6
		if above >= work.Top {
			y = above
		} else {
			y = work.Bottom - height - 6
		}
	}
	if y < work.Top {
		y = work.Top + 6
	}
	return x, y
}
