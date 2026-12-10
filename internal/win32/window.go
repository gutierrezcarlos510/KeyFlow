//go:build windows

package win32

import (
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32Win               = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow = user32Win.NewProc("GetForegroundWindow")
	procGetWindowThreadPID  = user32Win.NewProc("GetWindowThreadProcessId")
	procGetWindowTextW      = user32Win.NewProc("GetWindowTextW")
	procGetWindowTextLenW   = user32Win.NewProc("GetWindowTextLengthW")
)

// ActiveWindowInfo describes the current foreground window and its owning process.
type ActiveWindowInfo struct {
	HWND        uintptr `json:"hwnd"`
	PID         uint32  `json:"pid"`
	ThreadID    uint32  `json:"threadId"`
	ProcessName string  `json:"processName"`
	Title       string  `json:"title"`
}

// GetActiveWindowInfo inspects the current foreground Win32 window and executable name.
func GetActiveWindowInfo() ActiveWindowInfo {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ActiveWindowInfo{}
	}

	var pid uint32
	tid, _, _ := procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))

	title := readWindowTitle(hwnd)
	procName := readProcessName(pid)

	return ActiveWindowInfo{
		HWND:        hwnd,
		PID:         pid,
		ThreadID:    uint32(tid),
		ProcessName: procName,
		Title:       title,
	}
}

func readWindowTitle(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLenW.Call(hwnd)
	if n == 0 || n > 512 {
		if n > 512 {
			n = 512
		} else {
			return ""
		}
	}
	buf := make([]uint16, n+1)
	ret, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ret == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:ret])
}

func readProcessName(pid uint32) string {
	if pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)

	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	full := windows.UTF16ToString(buf[:size])
	return strings.ToLower(filepath.Base(full))
}

func unmanagedPtr(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}

// IsWhatsAppWindow reports whether the active foreground window belongs to
// WhatsApp Desktop or a browser tab titled WhatsApp.
func IsWhatsAppWindow(info ActiveWindowInfo) bool {
	proc := strings.ToLower(info.ProcessName)
	if strings.Contains(proc, "whatsapp") {
		return true
	}
	switch proc {
	case "chrome.exe", "msedge.exe", "brave.exe", "firefox.exe", "opera.exe", "vivaldi.exe":
		return strings.Contains(strings.ToLower(info.Title), "whatsapp")
	default:
		return false
	}
}
