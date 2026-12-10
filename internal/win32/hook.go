//go:build windows

package win32

import (
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32Hook              = windows.NewLazySystemDLL("user32.dll")
	kernel32Hook            = windows.NewLazySystemDLL("kernel32.dll")
	procSetWindowsHookExW   = user32Hook.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = user32Hook.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = user32Hook.NewProc("CallNextHookEx")
	procGetMessageW         = user32Hook.NewProc("GetMessageW")
	procTranslateMessage    = user32Hook.NewProc("TranslateMessage")
	procDispatchMessageW    = user32Hook.NewProc("DispatchMessageW")
	procPostThreadMessageW  = user32Hook.NewProc("PostThreadMessageW")
	procGetKeyboardState    = user32Hook.NewProc("GetKeyboardState")
	procGetKeyboardLayout   = user32Hook.NewProc("GetKeyboardLayout")
	procToUnicodeEx         = user32Hook.NewProc("ToUnicodeEx")
	procGetKeyState         = user32Hook.NewProc("GetKeyState")
	procGetModuleHandleW    = kernel32Hook.NewProc("GetModuleHandleW")
	procGetCurrentThreadID  = kernel32Hook.NewProc("GetCurrentThreadId")
)

const (
	whKeyboardLL       = 13
	whMouseLL          = 14
	wmKeyDown          = 0x0100
	wmSysKeyDown       = 0x0104
	wmLButtonDown      = 0x0201
	wmRButtonDown      = 0x0204
	wmQuit             = 0x0012
	llkhfInjected      = 0x00000010
	llkhfLowerInjected = 0x00000002

	VKBack   uint16 = 0x08
	VKTab    uint16 = 0x09
	VKReturn uint16 = 0x0D
	VKEscape uint16 = 0x1B
	VKSpace  uint16 = 0x20
	VKPrior  uint16 = 0x21
	VKNext   uint16 = 0x22
	VKEnd    uint16 = 0x23
	VKHome   uint16 = 0x24
	VKLeft   uint16 = 0x25
	VKUp     uint16 = 0x26
	VKRight  uint16 = 0x27
	VKDown   uint16 = 0x28
	VKDelete uint16 = 0x2E
)

type kbdLLHookStruct struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

// HookCallbacks handles decoded keystrokes and mouse resets on the hook manager.
type HookCallbacks struct {
	OnChar        func(r rune, active ActiveWindowInfo) (suppress bool)
	OnSpecialKey  func(vk uint16, active ActiveWindowInfo) (suppress bool)
	OnMouseClick  func()
	OnPauseHotkey func()
}

// HotkeySpec defines a modifier + virtual key global hotkey.
type HotkeySpec struct {
	Ctrl  bool
	Alt   bool
	Shift bool
	VK    uint16
}

// ParseHotkey parses strings like "Ctrl+Alt+P" into a HotkeySpec.
func ParseHotkey(spec string) HotkeySpec {
	var out HotkeySpec
	for _, part := range strings.Split(spec, "+") {
		p := strings.ToUpper(strings.TrimSpace(part))
		switch p {
		case "CTRL", "CONTROL":
			out.Ctrl = true
		case "ALT":
			out.Alt = true
		case "SHIFT":
			out.Shift = true
		default:
			if len(p) == 1 && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= '0' && p[0] <= '9')) {
				out.VK = uint16(p[0])
			} else if strings.HasPrefix(p, "F") && len(p) <= 3 {
				// F1..F12
				var n int
				for _, ch := range p[1:] {
					if ch >= '0' && ch <= '9' {
						n = n*10 + int(ch-'0')
					}
				}
				if n >= 1 && n <= 12 {
					out.VK = uint16(0x70 + n - 1)
				}
			}
		}
	}
	return out
}

// InputHook installs global WH_KEYBOARD_LL and WH_MOUSE_LL hooks on a dedicated OS thread.
type InputHook struct {
	cb             HookCallbacks
	hotkeyMu       sync.RWMutex
	pauseHotkey    HotkeySpec
	threadID       uint32
	kbHook         uintptr
	mouseHook      uintptr
	pendingDeadKey rune
	running        atomic.Bool
}

// NewInputHook creates a new global input hook manager.
func NewInputHook(cb HookCallbacks, pauseHotkey string) *InputHook {
	return &InputHook{
		cb:          cb,
		pauseHotkey: ParseHotkey(pauseHotkey),
	}
}

// SetPauseHotkey updates the global pause hotkey dynamically.
func (h *InputHook) SetPauseHotkey(spec string) {
	h.hotkeyMu.Lock()
	defer h.hotkeyMu.Unlock()
	h.pauseHotkey = ParseHotkey(spec)
}

// Start installs the Windows hooks and runs the dedicated message pump until Stop is called.
func (h *InputHook) Start() error {
	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid, _, _ := procGetCurrentThreadID.Call()
		h.threadID = uint32(tid)
		hMod, _, _ := procGetModuleHandleW.Call(0)

		kbProc := windows.NewCallback(h.keyboardProc)
		mouseProc := windows.NewCallback(h.mouseProc)

		kb, _, err := procSetWindowsHookExW.Call(whKeyboardLL, kbProc, hMod, 0)
		if kb == 0 {
			ready <- err
			return
		}
		h.kbHook = kb

		ms, _, _ := procSetWindowsHookExW.Call(whMouseLL, mouseProc, hMod, 0)
		h.mouseHook = ms
		h.running.Store(true)
		ready <- nil

		var msg winMsg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}

		if h.kbHook != 0 {
			procUnhookWindowsHookEx.Call(h.kbHook)
			h.kbHook = 0
		}
		if h.mouseHook != 0 {
			procUnhookWindowsHookEx.Call(h.mouseHook)
			h.mouseHook = 0
		}
		h.running.Store(false)
	}()

	return <-ready
}

// Stop tears down the hooks and exits the hook message pump.
func (h *InputHook) Stop() {
	if h.threadID != 0 {
		procPostThreadMessageW.Call(uintptr(h.threadID), wmQuit, 0, 0)
	}
}

func (h *InputHook) mouseProc(nCode int32, wParam, lParam uintptr) uintptr {
	if nCode >= 0 && (wParam == wmLButtonDown || wParam == wmRButtonDown) {
		h.pendingDeadKey = 0
		if h.cb.OnMouseClick != nil {
			h.cb.OnMouseClick()
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func (h *InputHook) keyboardProc(nCode int32, wParam, lParam uintptr) uintptr {
	if nCode < 0 {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	if wParam != wmKeyDown && wParam != wmSysKeyDown {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	ev := (*kbdLLHookStruct)(unmanagedPtr(lParam))
	if ev.Flags&(llkhfInjected|llkhfLowerInjected) != 0 {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	vk := uint16(ev.VkCode)
	ctrlDown := isVKDown(vkControl)
	altDown := isVKDown(vkMenu)
	shiftDown := isVKDown(vkShift)
	winDown := isVKDown(0x5B) || isVKDown(0x5C)

	if h.matchesPauseHotkey(vk, ctrlDown, altDown, shiftDown) {
		h.pendingDeadKey = 0
		if h.cb.OnPauseHotkey != nil {
			go h.cb.OnPauseHotkey()
		}
		return 1
	}

	// Ignore standalone modifier key presses.
	if isModifierVK(vk) {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	active := GetActiveWindowInfo()

	// Ctrl/Alt/Win shortcuts (except AltGr = Ctrl+Alt) reset the rolling buffer.
	if winDown || (ctrlDown && !altDown) || (altDown && !ctrlDown) {
		h.pendingDeadKey = 0
		if h.cb.OnSpecialKey != nil {
			_ = h.cb.OnSpecialKey(0, active)
		}
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	switch vk {
	case VKBack, VKTab, VKReturn, VKEscape, VKSpace,
		VKPrior, VKNext, VKEnd, VKHome, VKLeft, VKUp, VKRight, VKDown, VKDelete:
		h.pendingDeadKey = 0
		if h.cb.OnSpecialKey != nil && h.cb.OnSpecialKey(vk, active) {
			return 1
		}
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	// Number keys 1..9 can accept a visible popup item without Shift.
	if !shiftDown && vk >= '1' && vk <= '9' {
		if h.cb.OnSpecialKey != nil && h.cb.OnSpecialKey(vk, active) {
			return 1
		}
	}

	// Translate printable character using active window's keyboard layout without mutating kernel dead-key state.
	ch, isDead := h.translateKeySafe(ev.VkCode, ev.ScanCode, active.ThreadID, shiftDown, ctrlDown && altDown)
	if isDead {
		r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	if ch != 0 && h.cb.OnChar != nil {
		if h.cb.OnChar(ch, active) {
			return 1
		}
	}

	r, _, _ := procCallNextHookEx.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func (h *InputHook) matchesPauseHotkey(vk uint16, ctrl, alt, shift bool) bool {
	h.hotkeyMu.RLock()
	spec := h.pauseHotkey
	h.hotkeyMu.RUnlock()
	if spec.VK == 0 {
		return false
	}
	return vk == spec.VK && ctrl == spec.Ctrl && alt == spec.Alt && shift == spec.Shift
}

func (h *InputHook) translateKeySafe(vkCode, scanCode uint32, fgThreadID uint32, shift, altGr bool) (rune, bool) {
	var state [256]byte
	procGetKeyboardState.Call(uintptr(unsafe.Pointer(&state[0])))

	if shift {
		state[vkShift] = 0x80
	} else {
		state[vkShift] = 0
	}
	if altGr {
		state[vkControl] = 0x80
		state[vkMenu] = 0x80
	}
	if isVKStateToggled(0x14) { // VK_CAPITAL
		state[0x14] = 0x01
	}

	hkl, _, _ := procGetKeyboardLayout.Call(uintptr(fgThreadID))
	var buf [8]uint16
	// Flag 0x4 (Win10 1607+) avoids mutating the kernel dead-key buffer.
	ret, _, _ := procToUnicodeEx.Call(
		uintptr(vkCode),
		uintptr(scanCode),
		uintptr(unsafe.Pointer(&state[0])),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		4,
		hkl,
	)
	n := int32(ret)
	if n == -1 {
		runes := utf16.Decode(buf[:1])
		if len(runes) > 0 {
			h.pendingDeadKey = runes[0]
		}
		return 0, true
	}
	if n <= 0 {
		h.pendingDeadKey = 0
		return 0, false
	}
	runes := utf16.Decode(buf[:n])
	if len(runes) == 0 {
		return 0, false
	}
	r := runes[0]
	if h.pendingDeadKey != 0 {
		combined := combineDeadKey(h.pendingDeadKey, r)
		h.pendingDeadKey = 0
		return combined, false
	}
	return r, false
}

func combineDeadKey(dead, base rune) rune {
	switch dead {
	case '´', '\'':
		switch base {
		case 'a':
			return 'á'
		case 'e':
			return 'é'
		case 'i':
			return 'í'
		case 'o':
			return 'ó'
		case 'u':
			return 'ú'
		case 'A':
			return 'Á'
		case 'E':
			return 'É'
		case 'I':
			return 'Í'
		case 'O':
			return 'Ó'
		case 'U':
			return 'Ú'
		}
	case '`':
		switch base {
		case 'a':
			return 'à'
		case 'e':
			return 'è'
		case 'i':
			return 'ì'
		case 'o':
			return 'ò'
		case 'u':
			return 'ù'
		}
	case '¨', '"':
		switch base {
		case 'u':
			return 'ü'
		case 'U':
			return 'Ü'
		}
	case '^':
		switch base {
		case 'a':
			return 'â'
		case 'e':
			return 'ê'
		case 'i':
			return 'î'
		case 'o':
			return 'ô'
		case 'u':
			return 'û'
		}
	case '~':
		switch base {
		case 'n':
			return 'ñ'
		case 'N':
			return 'Ñ'
		}
	}
	return base
}

func isVKDown(vk uint16) bool {
	s, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return s&0x8000 != 0
}

func isVKStateToggled(vk uint16) bool {
	s, _, _ := procGetKeyState.Call(uintptr(vk))
	return s&0x0001 != 0
}

func isModifierVK(vk uint16) bool {
	switch vk {
	case vkShift, vkControl, vkMenu, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0x5B, 0x5C:
		return true
	default:
		return false
	}
}
