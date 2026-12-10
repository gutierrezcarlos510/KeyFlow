//go:build windows

package win32

import (
	"testing"
	"unsafe"
)

func TestWin32StructLayoutsAMD64(t *testing.T) {
	if got := unsafe.Sizeof(win32Input{}); got != 40 {
		t.Fatalf("sizeof(INPUT) = %d, want 40", got)
	}
	if got := unsafe.Sizeof(guiThreadInfo{}); got != 72 {
		t.Fatalf("sizeof(GUITHREADINFO) = %d, want 72", got)
	}
	if got := unsafe.Sizeof(wndClassExW{}); got != 80 {
		t.Fatalf("sizeof(WNDCLASSEXW) = %d, want 80", got)
	}
	if got := unsafe.Sizeof(dropFiles{}); got != 20 {
		t.Fatalf("sizeof(DROPFILES) = %d, want 20", got)
	}
}

func TestIsWhatsAppWindow(t *testing.T) {
	if !IsWhatsAppWindow(ActiveWindowInfo{ProcessName: "WhatsApp.exe", Title: "WhatsApp"}) {
		t.Fatalf("expected WhatsApp.exe to be detected")
	}
	if !IsWhatsAppWindow(ActiveWindowInfo{ProcessName: "chrome.exe", Title: "(2) WhatsApp - Google Chrome"}) {
		t.Fatalf("expected Chrome WhatsApp Web tab to be detected")
	}
	if IsWhatsAppWindow(ActiveWindowInfo{ProcessName: "notepad.exe", Title: "Sin título: Bloc de notas"}) {
		t.Fatalf("expected Notepad not to be detected as WhatsApp")
	}
}

func TestParseHotkey(t *testing.T) {
	spec := ParseHotkey("Ctrl+Alt+P")
	if !spec.Ctrl || !spec.Alt || spec.Shift || spec.VK != 'P' {
		t.Fatalf("unexpected hotkey spec: %+v", spec)
	}
}

func TestDeadKeyCombination(t *testing.T) {
	if got := combineDeadKey('´', 'a'); got != 'á' {
		t.Fatalf("got %q, want 'á'", got)
	}
	if got := combineDeadKey('~', 'n'); got != 'ñ' {
		t.Fatalf("got %q, want 'ñ'", got)
	}
}

func TestTrayIconCreation(t *testing.T) {
	h1 := createProgrammaticTrayIcon(false)
	h2 := createProgrammaticTrayIcon(true)
	if h1 == 0 || h2 == 0 {
		t.Fatalf("expected non-zero HICON handles, got active=%v paused=%v", h1, h2)
	}
	procDestroyIcon.Call(h1)
	procDestroyIcon.Call(h2)
}
