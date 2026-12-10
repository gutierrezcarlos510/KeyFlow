//go:build windows

package win32

import (
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32Inj             = windows.NewLazySystemDLL("user32.dll")
	kernel32Inj           = windows.NewLazySystemDLL("kernel32.dll")
	procSendInput         = user32Inj.NewProc("SendInput")
	procOpenClipboard     = user32Inj.NewProc("OpenClipboard")
	procCloseClipboard    = user32Inj.NewProc("CloseClipboard")
	procEmptyClipboard    = user32Inj.NewProc("EmptyClipboard")
	procGetClipboardData  = user32Inj.NewProc("GetClipboardData")
	procSetClipboardData  = user32Inj.NewProc("SetClipboardData")
	procIsClipFmtAvail    = user32Inj.NewProc("IsClipboardFormatAvailable")
	procGetAsyncKeyState  = user32Inj.NewProc("GetAsyncKeyState")
	procGlobalAlloc       = kernel32Inj.NewProc("GlobalAlloc")
	procGlobalLock        = kernel32Inj.NewProc("GlobalLock")
	procGlobalUnlock      = kernel32Inj.NewProc("GlobalUnlock")
	procGlobalFree        = kernel32Inj.NewProc("GlobalFree")
)

const (
	inputKeyboard       = 1
	keyeventfExtended   = 0x0001
	keyeventfKeyUp      = 0x0002
	keyeventfUnicode    = 0x0004
	cfUnicodeText       = 13
	cfHDrop             = 15
	gmemMoveable        = 0x0002
	vkBack              = 0x08
	vkTab               = 0x09
	vkReturn            = 0x0D
	vkShift             = 0x10
	vkControl           = 0x11
	vkMenu              = 0x12
	vkLeft              = 0x25
	vkV                 = 0x56
)

type keybdInput struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

// win32Input matches Win32 INPUT on 64-bit Windows (40 bytes total).
type win32Input struct {
	Type uint32
	_    uint32
	Ki   keybdInput
	_pad [8]byte
}

// dropFiles matches Win32 DROPFILES (20 bytes).
type dropFiles struct {
	PFiles uint32
	Pt     winPoint
	FNC    int32
	FWide  int32
}

// AttachmentInjectOptions configures pasting an image/file via CF_HDROP and its caption.
type AttachmentInjectOptions struct {
	BackspaceCount     int
	FilePath           string
	Caption            string
	Delimiter          rune
	KeepDelimiter      bool
	CursorBack         int
	ClipboardThreshold int
	KeyDelayMs         int
	PasteDelayMs       int
	CaptionDelayMs     int
	AutoSendEnter      bool
}

var injectMu sync.Mutex

// InjectOptions configures how text is written back into the target application.
type InjectOptions struct {
	BackspaceCount     int
	Text               string
	Delimiter          rune
	KeepDelimiter      bool
	CursorBack         int
	ClipboardThreshold int
	KeyDelayMs         int
	PasteDelayMs       int
}

// ReadClipboardText returns current plain Unicode text from the Windows clipboard.
func ReadClipboardText() string {
	if !openClipboardRetry() {
		return ""
	}
	defer procCloseClipboard.Call()
	return readClipboardTextLocked()
}

// InjectExpansion erases the trigger/prefix, injects the expansion (via SendInput
// or atomic Clipboard Swap), optionally restores delimiter, and rewinds cursor.
func InjectExpansion(opts InjectOptions) {
	injectMu.Lock()
	defer injectMu.Unlock()

	releaseHeldModifiers()

	if opts.BackspaceCount > 0 {
		sendBackspaces(opts.BackspaceCount)
	}

	fullText := opts.Text
	if opts.KeepDelimiter && opts.Delimiter != 0 && opts.Delimiter != '\t' && opts.Delimiter != '\n' && opts.Delimiter != '\r' {
		fullText += string(opts.Delimiter)
	}

	useClipboard := strings.ContainsAny(fullText, "\r\n\t") ||
		utf8.RuneCountInString(fullText) > opts.ClipboardThreshold

	if fullText != "" {
		if useClipboard {
			pasteViaClipboardSwap(fullText, opts.PasteDelayMs)
		} else {
			sendUnicodeText(fullText, opts.KeyDelayMs)
		}
	}

	if opts.KeepDelimiter && (opts.Delimiter == '\t' || opts.Delimiter == '\n' || opts.Delimiter == '\r') {
		if opts.Delimiter == '\t' {
			sendVirtualKey(vkTab, false)
		} else {
			sendVirtualKey(vkReturn, false)
		}
	}

	if opts.CursorBack > 0 {
		// If we appended a delimiter after the expansion, step left past it too.
		extra := 0
		if opts.KeepDelimiter && opts.Delimiter != 0 {
			extra = 1
		}
		for i := 0; i < opts.CursorBack+extra; i++ {
			sendVirtualKey(vkLeft, true)
		}
	}
}

// InjectAttachmentWithCaption erases the trigger, pastes the file (CF_HDROP + Ctrl+V),
// waits for the app's preview modal (e.g. WhatsApp), injects the caption, and
// optionally presses Enter before restoring the prior clipboard text.
func InjectAttachmentWithCaption(opts AttachmentInjectOptions) {
	injectMu.Lock()
	defer injectMu.Unlock()

	releaseHeldModifiers()

	if opts.BackspaceCount > 0 {
		sendBackspaces(opts.BackspaceCount)
	}

	var prevText string
	var hadText bool
	if openClipboardRetry() {
		avail, _, _ := procIsClipFmtAvail.Call(cfUnicodeText)
		if avail != 0 {
			prevText = readClipboardTextLocked()
			hadText = true
		}
		ok := setClipboardHDropLocked(opts.FilePath)
		procCloseClipboard.Call()
		if !ok {
			if opts.Caption != "" {
				sendUnicodeText(opts.Caption, opts.KeyDelayMs)
			}
			return
		}
	} else {
		return
	}

	// Paste attachment with Ctrl+V.
	sendCtrlV()

	delay := opts.CaptionDelayMs
	if delay <= 0 {
		delay = 600
	}
	time.Sleep(time.Duration(delay) * time.Millisecond)

	if opts.Caption != "" {
		useClipboard := strings.ContainsAny(opts.Caption, "\r\n\t") ||
			utf8.RuneCountInString(opts.Caption) > opts.ClipboardThreshold
		if useClipboard {
			if openClipboardRetry() {
				_ = setClipboardTextLocked(strings.ReplaceAll(opts.Caption, "\n", "\r\n"))
				procCloseClipboard.Call()
				sendCtrlV()
				pasteWait := opts.PasteDelayMs
				if pasteWait <= 0 {
					pasteWait = 120
				}
				time.Sleep(time.Duration(pasteWait) * time.Millisecond)
			} else {
				sendUnicodeText(opts.Caption, opts.KeyDelayMs)
			}
		} else {
			sendUnicodeText(opts.Caption, opts.KeyDelayMs)
		}

		for i := 0; i < opts.CursorBack; i++ {
			sendVirtualKey(vkLeft, true)
		}
	}

	if opts.AutoSendEnter {
		time.Sleep(80 * time.Millisecond)
		sendVirtualKey(vkReturn, false)
	}

	if openClipboardRetry() {
		if hadText {
			_ = setClipboardTextLocked(prevText)
		} else {
			procEmptyClipboard.Call()
		}
		procCloseClipboard.Call()
	}
}

func sendCtrlV() {
	sendInputs([]win32Input{
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkControl}},
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkV}},
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkV, DwFlags: keyeventfKeyUp}},
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkControl, DwFlags: keyeventfKeyUp}},
	})
}

func setClipboardHDropLocked(filePath string) bool {
	procEmptyClipboard.Call()
	u16, err := windows.UTF16FromString(filePath)
	if err != nil {
		return false
	}
	// Double null-terminated file list after DROPFILES header.
	u16 = append(u16, 0)
	hdrSize := int(unsafe.Sizeof(dropFiles{}))
	totalBytes := uintptr(hdrSize + len(u16)*2)

	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, totalBytes)
	if hMem == 0 {
		return false
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	base := unmanagedPtr(ptr)
	hdr := (*dropFiles)(base)
	*hdr = dropFiles{
		PFiles: uint32(hdrSize),
		FWide:  1,
	}
	dst := unsafe.Slice((*uint16)(unsafe.Add(base, hdrSize)), len(u16))
	copy(dst, u16)
	procGlobalUnlock.Call(hMem)

	res, _, _ := procSetClipboardData.Call(cfHDrop, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	return true
}

func releaseHeldModifiers() {
	for _, vk := range []uint16{vkShift, vkControl, vkMenu} {
		state, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
		if state&0x8000 != 0 {
			in := []win32Input{
				{Type: inputKeyboard, Ki: keybdInput{WVk: vk, DwFlags: keyeventfKeyUp}},
			}
			sendInputs(in)
		}
	}
}

func sendBackspaces(count int) {
	inputs := make([]win32Input, 0, count*2)
	for i := 0; i < count; i++ {
		inputs = append(inputs,
			win32Input{Type: inputKeyboard, Ki: keybdInput{WVk: vkBack}},
			win32Input{Type: inputKeyboard, Ki: keybdInput{WVk: vkBack, DwFlags: keyeventfKeyUp}},
		)
	}
	sendInputs(inputs)
}

func sendVirtualKey(vk uint16, extended bool) {
	var extFlag uint32
	if extended {
		extFlag = keyeventfExtended
	}
	inputs := []win32Input{
		{Type: inputKeyboard, Ki: keybdInput{WVk: vk, DwFlags: extFlag}},
		{Type: inputKeyboard, Ki: keybdInput{WVk: vk, DwFlags: extFlag | keyeventfKeyUp}},
	}
	sendInputs(inputs)
}

func sendUnicodeText(text string, keyDelayMs int) {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	units := utf16.Encode([]rune(normalized))
	if keyDelayMs <= 0 {
		inputs := make([]win32Input, 0, len(units)*2)
		for _, u := range units {
			if u == '\n' {
				inputs = append(inputs,
					win32Input{Type: inputKeyboard, Ki: keybdInput{WVk: vkReturn}},
					win32Input{Type: inputKeyboard, Ki: keybdInput{WVk: vkReturn, DwFlags: keyeventfKeyUp}},
				)
				continue
			}
			inputs = append(inputs,
				win32Input{Type: inputKeyboard, Ki: keybdInput{WScan: u, DwFlags: keyeventfUnicode}},
				win32Input{Type: inputKeyboard, Ki: keybdInput{WScan: u, DwFlags: keyeventfUnicode | keyeventfKeyUp}},
			)
		}
		sendInputs(inputs)
		return
	}

	delay := time.Duration(keyDelayMs) * time.Millisecond
	for _, u := range units {
		if u == '\n' {
			sendVirtualKey(vkReturn, false)
		} else {
			sendInputs([]win32Input{
				{Type: inputKeyboard, Ki: keybdInput{WScan: u, DwFlags: keyeventfUnicode}},
				{Type: inputKeyboard, Ki: keybdInput{WScan: u, DwFlags: keyeventfUnicode | keyeventfKeyUp}},
			})
		}
		time.Sleep(delay)
	}
}

func pasteViaClipboardSwap(text string, pasteDelayMs int) {
	if pasteDelayMs <= 0 {
		pasteDelayMs = 120
	}

	var prevText string
	var hadText bool
	if openClipboardRetry() {
		avail, _, _ := procIsClipFmtAvail.Call(cfUnicodeText)
		if avail != 0 {
			prevText = readClipboardTextLocked()
			hadText = true
		}
		_ = setClipboardTextLocked(strings.ReplaceAll(text, "\n", "\r\n"))
		procCloseClipboard.Call()
	} else {
		sendUnicodeText(text, 0)
		return
	}

	// Send Ctrl+V
	sendInputs([]win32Input{
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkControl}},
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkV}},
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkV, DwFlags: keyeventfKeyUp}},
		{Type: inputKeyboard, Ki: keybdInput{WVk: vkControl, DwFlags: keyeventfKeyUp}},
	})

	time.Sleep(time.Duration(pasteDelayMs) * time.Millisecond)

	if openClipboardRetry() {
		if hadText {
			_ = setClipboardTextLocked(prevText)
		} else {
			procEmptyClipboard.Call()
		}
		procCloseClipboard.Call()
	}
}

func openClipboardRetry() bool {
	for i := 0; i < 6; i++ {
		ok, _, _ := procOpenClipboard.Call(0)
		if ok != 0 {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func readClipboardTextLocked() string {
	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return ""
	}
	defer procGlobalUnlock.Call(h)
	return windows.UTF16PtrToString((*uint16)(unmanagedPtr(ptr)))
}

func setClipboardTextLocked(text string) bool {
	procEmptyClipboard.Call()
	u16, err := windows.UTF16FromString(text)
	if err != nil {
		return false
	}
	bytesLen := uintptr(len(u16) * 2)
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, bytesLen)
	if hMem == 0 {
		return false
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	dst := unsafe.Slice((*uint16)(unmanagedPtr(ptr)), len(u16))
	copy(dst, u16)
	procGlobalUnlock.Call(hMem)

	res, _, _ := procSetClipboardData.Call(cfUnicodeText, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return false
	}
	return true
}

func sendInputs(inputs []win32Input) {
	if len(inputs) == 0 {
		return
	}
	procSendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		unsafe.Sizeof(win32Input{}),
	)
}
