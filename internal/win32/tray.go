//go:build windows

package win32

import (
	"bytes"
	_ "embed"
	"image/png"
	"os"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed trayicon.png
var embeddedTrayIconPNG []byte

var (
	shell32Tray           = windows.NewLazySystemDLL("shell32.dll")
	user32Tray            = windows.NewLazySystemDLL("user32.dll")
	gdi32Tray             = windows.NewLazySystemDLL("gdi32.dll")
	procShellNotifyIconW  = shell32Tray.NewProc("Shell_NotifyIconW")
	procCreatePopupMenu   = user32Tray.NewProc("CreatePopupMenu")
	procAppendMenuW       = user32Tray.NewProc("AppendMenuW")
	procTrackPopupMenuEx  = user32Tray.NewProc("TrackPopupMenuEx")
	procDestroyMenu       = user32Tray.NewProc("DestroyMenu")
	procSetForegroundWnd  = user32Tray.NewProc("SetForegroundWindow")
	procCreateIconInd     = user32Tray.NewProc("CreateIconIndirect")
	procDestroyIcon       = user32Tray.NewProc("DestroyIcon")
	procCreateBitmap      = gdi32Tray.NewProc("CreateBitmap")
)

const (
	nimAdd        = 0x00000000
	nimModify     = 0x00000001
	nimDelete     = 0x00000002
	nifMessage    = 0x00000001
	nifIcon       = 0x00000002
	nifTip        = 0x00000004
	wmLButtonUp   = 0x0202
	wmLButtonDbl  = 0x0203
	wmRButtonUp   = 0x0205
	mfString      = 0x00000000
	mfChecked     = 0x00000008
	mfSeparator   = 0x00000800
	tpmRightAlign = 0x0008
	tpmReturnCmd  = 0x0100

	trayMenuShow   = 1001
	trayMenuPause  = 1002
	trayMenuAuto   = 1003
	trayMenuQuit   = 1004
)

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

// TrayCallbacks defines user actions triggered from the Windows notification tray.
type TrayCallbacks struct {
	OnShowManager   func()
	OnTogglePause   func()
	OnToggleAuto    func()
	OnQuit          func()
	IsPaused        func() bool
	IsAutoEnabled   func() bool
}

// TrayController manages the KeyFlow system tray icon and context menu.
type TrayController struct {
	mu         sync.Mutex
	hwnd       uintptr
	showMsgID  uint32
	iconActive uintptr
	iconPaused uintptr
	cb         TrayCallbacks
	added      bool
}

// NewTrayController creates a tray controller bound to the provided callbacks.
func NewTrayController(showMsgID uint32, cb TrayCallbacks) *TrayController {
	return &TrayController{
		showMsgID: showMsgID,
		cb:        cb,
	}
}

func (t *TrayController) createWindow(hInst uintptr) error {
	clsName, _ := windows.UTF16PtrFromString("KeyFlowTrayClass")
	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   windows.NewCallback(t.wndProc),
		HInstance:     hInst,
		LpszClassName: clsName,
	}
	atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return err
	}

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(clsName)),
		0,
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return err
	}
	t.hwnd = hwnd
	t.iconActive = createProgrammaticTrayIcon(false)
	t.iconPaused = createProgrammaticTrayIcon(true)
	t.addOrUpdate(false)
	return nil
}

// UpdateStatus refreshes the tray icon and tooltip to reflect active/paused state.
func (t *TrayController) UpdateStatus(paused bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.hwnd == 0 {
		return
	}
	t.addOrUpdate(paused)
}

// Remove deletes the tray icon and frees native icon handles.
func (t *TrayController) Remove() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.added && t.hwnd != 0 {
		nid := notifyIconDataW{
			CbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
			HWnd:   t.hwnd,
			UID:    1,
		}
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
		t.added = false
	}
	if t.iconActive != 0 {
		procDestroyIcon.Call(t.iconActive)
		t.iconActive = 0
	}
	if t.iconPaused != 0 {
		procDestroyIcon.Call(t.iconPaused)
		t.iconPaused = 0
	}
}

func (t *TrayController) addOrUpdate(paused bool) {
	icon := t.iconActive
	tip := "KeyFlow — Activo"
	if paused {
		icon = t.iconPaused
		tip = "KeyFlow — Pausado"
	}
	nid := notifyIconDataW{
		CbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:             t.hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmAppTrayEvent,
		HIcon:            icon,
	}
	copyUTF16(nid.SzTip[:], tip)
	op := uintptr(nimAdd)
	if t.added {
		op = nimModify
	}
	procShellNotifyIconW.Call(op, uintptr(unsafe.Pointer(&nid)))
	t.added = true
}

func (t *TrayController) wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if t.showMsgID != 0 && msg == t.showMsgID {
		if t.cb.OnShowManager != nil {
			go t.cb.OnShowManager()
		}
		return 0
	}

	if msg == wmAppTrayEvent {
		switch uint32(lParam) {
		case wmLButtonDbl, wmLButtonUp:
			if t.cb.OnShowManager != nil {
				go t.cb.OnShowManager()
			}
		case wmRButtonUp:
			t.showContextMenu(hwnd)
		}
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (t *TrayController) showContextMenu(hwnd uintptr) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	paused := t.cb.IsPaused != nil && t.cb.IsPaused()
	autoOn := t.cb.IsAutoEnabled != nil && t.cb.IsAutoEnabled()

	appendMenuStr(menu, mfString, trayMenuShow, "Abrir KeyFlow")
	pauseFlags := uint32(mfString)
	if paused {
		pauseFlags |= mfChecked
	}
	appendMenuStr(menu, pauseFlags, trayMenuPause, "Pausar expansión")

	autoFlags := uint32(mfString)
	if autoOn {
		autoFlags |= mfChecked
	}
	appendMenuStr(menu, autoFlags, trayMenuAuto, "Auto Complete activo")
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	appendMenuStr(menu, mfString, trayMenuQuit, "Salir")

	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWnd.Call(hwnd)
	cmd, _, _ := procTrackPopupMenuEx.Call(
		menu,
		tpmRightAlign|tpmReturnCmd,
		uintptr(pt.X),
		uintptr(pt.Y),
		hwnd,
		0,
	)

	switch cmd {
	case trayMenuShow:
		if t.cb.OnShowManager != nil {
			go t.cb.OnShowManager()
		}
	case trayMenuPause:
		if t.cb.OnTogglePause != nil {
			go t.cb.OnTogglePause()
		}
	case trayMenuAuto:
		if t.cb.OnToggleAuto != nil {
			go t.cb.OnToggleAuto()
		}
	case trayMenuQuit:
		if t.cb.OnQuit != nil {
			go t.cb.OnQuit()
		}
	}
}

func appendMenuStr(menu uintptr, flags uint32, id uintptr, label string) {
	ptr, err := windows.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	procAppendMenuW.Call(menu, uintptr(flags), id, uintptr(unsafe.Pointer(ptr)))
}

func copyUTF16(dst []uint16, s string) {
	u16, err := windows.UTF16FromString(s)
	if err != nil {
		return
	}
	n := len(u16)
	if n > len(dst) {
		n = len(dst)
		u16[n-1] = 0
	}
	copy(dst, u16[:n])
}

// createProgrammaticTrayIcon builds a 32x32 HICON from the embedded KeyFlow icon PNG
// (with a subtle amber status indicator when paused).
func createProgrammaticTrayIcon(paused bool) uintptr {
	const size = 32
	var pixels [size * size]uint32

	img, err := png.Decode(bytes.NewReader(embeddedTrayIconPNG))
	if err == nil {
		b := img.Bounds()
		for y := 0; y < size && y < b.Dy(); y++ {
			for x := 0; x < size && x < b.Dx(); x++ {
				r16, g16, b16, a16 := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
				a := uint32(a16 >> 8)
				r := uint32(r16 >> 8)
				g := uint32(g16 >> 8)
				bl := uint32(b16 >> 8)
				if paused && a > 0 {
					// Slightly dim + amber pause dot in bottom-right corner
					r = (r * 3) / 4
					g = (g * 3) / 4
					bl = (bl * 3) / 4
				}
				pixels[y*size+x] = (a << 24) | (r << 16) | (g << 8) | bl
			}
		}
	}

	if paused {
		// Draw an 8x8 amber dot in the bottom-right corner so paused state stays obvious.
		for y := 22; y < 30; y++ {
			for x := 22; x < 30; x++ {
				dx := x - 26
				dy := y - 26
				if dx*dx+dy*dy <= 14 {
					pixels[y*size+x] = 0xFFF59E0B
				}
			}
		}
	}

	var mask [size * size]uint16
	colorBmp, _, _ := procCreateBitmap.Call(size, size, 1, 32, uintptr(unsafe.Pointer(&pixels[0])))
	maskBmp, _, _ := procCreateBitmap.Call(size, size, 1, 1, uintptr(unsafe.Pointer(&mask[0])))
	if colorBmp == 0 || maskBmp == 0 {
		if colorBmp != 0 {
			procDeleteObject.Call(colorBmp)
		}
		if maskBmp != 0 {
			procDeleteObject.Call(maskBmp)
		}
		return 0
	}
	defer procDeleteObject.Call(colorBmp)
	defer procDeleteObject.Call(maskBmp)

	ii := iconInfo{
		FIcon:    1,
		HbmMask:  maskBmp,
		HbmColor: colorBmp,
	}
	hIcon, _, _ := procCreateIconInd.Call(uintptr(unsafe.Pointer(&ii)))
	return hIcon
}

// SetStartupWithWindows registers or unregisters KeyFlow under HKCU Run.
func SetStartupWithWindows(enabled bool, portable bool) error {
	key, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`,
		registry.SET_VALUE|registry.QUERY_VALUE,
	)
	if err != nil {
		return err
	}
	defer key.Close()

	if !enabled {
		err := key.DeleteValue("KeyFlow")
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := `"` + exe + `" --minimized`
	if portable {
		cmd += " --portable"
	}
	return key.SetStringValue("KeyFlow", cmd)
}

// IsStartupRegistered checks whether KeyFlow is currently registered to start with Windows.
func IsStartupRegistered() bool {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return false
	}
	defer key.Close()
	val, _, err := key.GetStringValue("KeyFlow")
	return err == nil && strings.TrimSpace(val) != ""
}
