//go:build windows

package win32

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32Pop             = windows.NewLazySystemDLL("user32.dll")
	gdi32Pop              = windows.NewLazySystemDLL("gdi32.dll")
	procRegisterClassExW  = user32Pop.NewProc("RegisterClassExW")
	procCreateWindowExW   = user32Pop.NewProc("CreateWindowExW")
	procShowWindow        = user32Pop.NewProc("ShowWindow")
	procSetWindowPos      = user32Pop.NewProc("SetWindowPos")
	procInvalidateRect    = user32Pop.NewProc("InvalidateRect")
	procBeginPaint        = user32Pop.NewProc("BeginPaint")
	procEndPaint          = user32Pop.NewProc("EndPaint")
	procDefWindowProcW    = user32Pop.NewProc("DefWindowProcW")
	procFillRect          = user32Pop.NewProc("FillRect")
	procDrawTextW         = user32Pop.NewProc("DrawTextW")
	procGetClientRect     = user32Pop.NewProc("GetClientRect")
	procCreateSolidBrush  = gdi32Pop.NewProc("CreateSolidBrush")
	procCreateFontW       = gdi32Pop.NewProc("CreateFontW")
	procSelectObject      = gdi32Pop.NewProc("SelectObject")
	procDeleteObject      = gdi32Pop.NewProc("DeleteObject")
	procSetTextColor      = gdi32Pop.NewProc("SetTextColor")
	procSetBkMode         = gdi32Pop.NewProc("SetBkMode")
	procCreateCompatDC    = gdi32Pop.NewProc("CreateCompatibleDC")
	procCreateCompatBmp   = gdi32Pop.NewProc("CreateCompatibleBitmap")
	procBitBlt            = gdi32Pop.NewProc("BitBlt")
	procDeleteDC          = gdi32Pop.NewProc("DeleteDC")
)

const (
	wsPopup           = 0x80000000
	wsBorder          = 0x00800000
	wsExTopmost       = 0x00000008
	wsExToolWindow    = 0x00000080
	wsExNoActivate    = 0x08000000
	swHide            = 0
	swShowNoActivate  = 4
	swpNoActivate     = 0x0010
	swpShowWindow     = 0x0040
	hwndTopmost       = ^uintptr(0) // (HWND)-1
	wmCreate          = 0x0001
	wmDestroy         = 0x0002
	wmPaint           = 0x000F
	wmEraseBkgnd      = 0x0014
	wmMouseActivate   = 0x0021
	maNoActivate      = 3
	wmApp             = 0x8000
	wmAppSyncPopup    = wmApp + 10
	wmAppHidePopup    = wmApp + 11
	wmAppTrayEvent    = wmApp + 20
	wmCommand         = 0x0111
	dtLeft            = 0x00000000
	dtRight           = 0x00000002
	dtVCenter         = 0x00000004
	dtSingleLine      = 0x00000020
	dtEndEllipsis     = 0x00008000
	transparentBkMode = 1
	srcCopy           = 0x00CC0020
)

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
	Hdc         uintptr
	FErase      int32
	RcPaint     winRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

// PopupItem is one selectable row in the non-activating Win32 popup.
type PopupItem struct {
	Label string
	Badge string
	Value string
}

// PopupMode distinguishes Auto Complete vs snippet multiple-choice menus.
type PopupMode int

const (
	PopupModeAutoComplete PopupMode = iota
	PopupModeSelect
	PopupModeQuickMenu
)

// PopupWindow renders a non-activating, always-on-top suggestion list near the caret.
type PopupWindow struct {
	mu          sync.Mutex
	hwnd        uintptr
	trayHwnd    uintptr
	visible     atomic.Bool
	mode        PopupMode
	header      string
	tabs        []string
	activeTab   int
	items       []PopupItem
	selected    int
	dark        bool
	pos         CaretPos
	onAccept    func(item PopupItem, mode PopupMode)
	onTabChange func(tab string)
	tray        *TrayController
}

const (
	popupWidth   int32 = 340
	popupHeaderH int32 = 24
	popupTabsH   int32 = 26
	popupRowH    int32 = 28
	popupPadding int32 = 4
)

// NewPopupWindow initializes the Win32 UI thread hosting both the floating popup
// and the hidden tray message window.
func NewPopupWindow(dark bool, onAccept func(item PopupItem, mode PopupMode), onTabChange func(tab string), tray *TrayController) (*PopupWindow, error) {
	pw := &PopupWindow{
		dark:        dark,
		onAccept:    onAccept,
		onTabChange: onTabChange,
		tray:        tray,
	}

	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		clsName, _ := windows.UTF16PtrFromString("KeyFlowPopupClass")
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			LpfnWndProc:   windows.NewCallback(pw.wndProc),
			HInstance:     hInst,
			LpszClassName: clsName,
		}
		atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 {
			ready <- err
			return
		}

		hwnd, _, err := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate,
			uintptr(unsafe.Pointer(clsName)),
			0,
			wsPopup|wsBorder,
			0, 0, uintptr(popupWidth), 120,
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			ready <- err
			return
		}
		pw.hwnd = hwnd

		if pw.tray != nil {
			if err := pw.tray.createWindow(hInst); err != nil {
				ready <- err
				return
			}
		}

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
	}()

	if err := <-ready; err != nil {
		return nil, err
	}
	return pw, nil
}

// IsVisible reports whether the floating popup is currently displayed.
func (p *PopupWindow) IsVisible() bool {
	return p.visible.Load()
}

// Mode returns the active popup mode.
func (p *PopupWindow) Mode() PopupMode {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.mode
}

// SetDark updates the popup color palette.
func (p *PopupWindow) SetDark(dark bool) {
	p.mu.Lock()
	p.dark = dark
	p.mu.Unlock()
	if p.hwnd != 0 && p.visible.Load() {
		procInvalidateRect.Call(p.hwnd, 0, 0)
	}
}

// Show displays or updates the popup with items anchored near pos.
func (p *PopupWindow) Show(mode PopupMode, header string, items []PopupItem, pos CaretPos) {
	p.ShowWithTabs(mode, header, nil, 0, items, pos)
}

// ShowWithTabs displays or updates the popup with optional horizontal category tabs.
func (p *PopupWindow) ShowWithTabs(mode PopupMode, header string, tabs []string, activeTab int, items []PopupItem, pos CaretPos) {
	if len(items) == 0 && len(tabs) == 0 {
		p.Hide()
		return
	}
	p.mu.Lock()
	p.mode = mode
	p.header = header
	if len(tabs) > 0 {
		p.tabs = make([]string, len(tabs))
		copy(p.tabs, tabs)
		if activeTab < 0 || activeTab >= len(tabs) {
			activeTab = 0
		}
		p.activeTab = activeTab
	} else {
		p.tabs = nil
		p.activeTab = 0
	}
	p.items = make([]PopupItem, len(items))
	copy(p.items, items)
	p.selected = 0
	p.pos = pos
	p.mu.Unlock()
	p.visible.Store(true)
	procPostMessageW.Call(p.hwnd, wmAppSyncPopup, 0, 0)
}

// Hide closes the popup without changing window focus.
func (p *PopupWindow) Hide() {
	if !p.visible.Swap(false) {
		return
	}
	p.mu.Lock()
	p.items = nil
	p.tabs = nil
	p.activeTab = 0
	p.selected = 0
	p.mu.Unlock()
	procPostMessageW.Call(p.hwnd, wmAppHidePopup, 0, 0)
}

// MoveTab cycles the active horizontal category tab and returns its name.
func (p *PopupWindow) MoveTab(delta int) (string, bool) {
	p.mu.Lock()
	n := len(p.tabs)
	if n <= 1 {
		p.mu.Unlock()
		return "", false
	}
	p.activeTab = (p.activeTab + delta + n) % n
	tab := p.tabs[p.activeTab]
	p.mu.Unlock()
	return tab, true
}

// MoveSelection moves the highlighted row up or down.
func (p *PopupWindow) MoveSelection(delta int) {
	p.mu.Lock()
	n := len(p.items)
	if n > 0 {
		p.selected = (p.selected + delta + n) % n
	}
	p.mu.Unlock()
	if p.hwnd != 0 && p.visible.Load() {
		procInvalidateRect.Call(p.hwnd, 0, 0)
	}
}

// AcceptSelected confirms the currently highlighted item and hides the popup.
func (p *PopupWindow) AcceptSelected() (PopupItem, PopupMode, bool) {
	p.mu.Lock()
	if !p.visible.Load() || len(p.items) == 0 || p.selected < 0 || p.selected >= len(p.items) {
		p.mu.Unlock()
		return PopupItem{}, PopupModeAutoComplete, false
	}
	item := p.items[p.selected]
	mode := p.mode
	p.mu.Unlock()
	p.Hide()
	return item, mode, true
}

// AcceptIndex confirms a 0-based index (used for 1..9 quick selection).
func (p *PopupWindow) AcceptIndex(idx int) (PopupItem, PopupMode, bool) {
	p.mu.Lock()
	if !p.visible.Load() || idx < 0 || idx >= len(p.items) {
		p.mu.Unlock()
		return PopupItem{}, PopupModeAutoComplete, false
	}
	item := p.items[idx]
	mode := p.mode
	p.mu.Unlock()
	p.Hide()
	return item, mode, true
}

// Close destroys the Win32 UI windows and ends the message loop.
func (p *PopupWindow) Close() {
	if p.tray != nil {
		p.tray.Remove()
	}
	if p.hwnd != 0 {
		procPostMessageW.Call(p.hwnd, wmDestroy, 0, 0)
	}
}

func (p *PopupWindow) wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmMouseActivate:
		return maNoActivate
	case wmEraseBkgnd:
		return 1
	case wmLButtonDown:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16(lParam >> 16))
		p.mu.Lock()
		offset := popupPadding
		if p.header != "" {
			offset += popupHeaderH
		}
		if len(p.tabs) > 0 {
			if y >= offset && y < offset+popupTabsH {
				tabW := (popupWidth - 8) / int32(len(p.tabs))
				if tabW < 1 {
					tabW = 1
				}
				tIdx := int((x - 4) / tabW)
				if tIdx >= 0 && tIdx < len(p.tabs) {
					p.activeTab = tIdx
					tab := p.tabs[tIdx]
					p.mu.Unlock()
					if p.onTabChange != nil {
						go p.onTabChange(tab)
					}
					return 0
				}
			}
			offset += popupTabsH
		}
		idx := int((y - offset) / popupRowH)
		p.mu.Unlock()
		if item, mode, ok := p.AcceptIndex(idx); ok && p.onAccept != nil {
			go p.onAccept(item, mode)
		}
		return 0
	case wmAppSyncPopup:
		p.mu.Lock()
		rowCount := int32(len(p.items))
		if rowCount == 0 {
			rowCount = 1
		}
		hasHeader := p.header != ""
		hasTabs := len(p.tabs) > 0
		pos := p.pos
		p.mu.Unlock()

		height := rowCount*popupRowH + popupPadding*2
		if hasHeader {
			height += popupHeaderH
		}
		if hasTabs {
			height += popupTabsH
		}
		x, y := ClampToMonitor(pos, popupWidth, height)
		procSetWindowPos.Call(
			hwnd,
			hwndTopmost,
			uintptr(x),
			uintptr(y),
			uintptr(popupWidth),
			uintptr(height),
			swpNoActivate|swpShowWindow,
		)
		procShowWindow.Call(hwnd, swShowNoActivate)
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmAppHidePopup:
		procShowWindow.Call(hwnd, swHide)
		return 0
	case wmPaint:
		p.paint(hwnd)
		return 0
	case wmDestroy:
		procPostThreadMessageW.Call(0, wmQuit, 0, 0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func (p *PopupWindow) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var rc winRect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	memDC, _, _ := procCreateCompatDC.Call(hdc)
	bmp, _, _ := procCreateCompatBmp.Call(hdc, uintptr(w), uintptr(h))
	oldBmp, _, _ := procSelectObject.Call(memDC, bmp)
	defer func() {
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(bmp)
		procDeleteDC.Call(memDC)
	}()

	p.mu.Lock()
	items := make([]PopupItem, len(p.items))
	copy(items, p.items)
	tabs := make([]string, len(p.tabs))
	copy(tabs, p.tabs)
	activeTab := p.activeTab
	selected := p.selected
	header := p.header
	dark := p.dark
	p.mu.Unlock()

	// COLORREF is 0x00BBGGRR
	bgColor := uintptr(0x00241F1B)
	selBgColor := uintptr(0x006B4F2A)
	tabBgColor := uintptr(0x00332C26)
	textColor := uintptr(0x00F4F4F5)
	mutedColor := uintptr(0x00A1A1AA)
	if !dark {
		bgColor = 0x00FFFFFF
		selBgColor = 0x00F6E5D4
		tabBgColor = 0x00F1F5F9
		textColor = 0x0018181B
		mutedColor = 0x0071717A
	}

	bgBrush, _, _ := procCreateSolidBrush.Call(bgColor)
	selBrush, _, _ := procCreateSolidBrush.Call(selBgColor)
	tabBrush, _, _ := procCreateSolidBrush.Call(tabBgColor)
	defer procDeleteObject.Call(bgBrush)
	defer procDeleteObject.Call(selBrush)
	defer procDeleteObject.Call(tabBrush)

	procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rc)), bgBrush)
	procSetBkMode.Call(memDC, transparentBkMode)

	fontName, _ := windows.UTF16PtrFromString("Segoe UI")
	fontHeight := int32(-15)
	smallHeight := int32(-12)
	font, _, _ := procCreateFontW.Call(
		uintptr(fontHeight), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(fontName)),
	)
	smallFont, _, _ := procCreateFontW.Call(
		uintptr(smallHeight), 0, 0, 0, 500, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(fontName)),
	)
	oldFont, _, _ := procSelectObject.Call(memDC, font)
	defer func() {
		procSelectObject.Call(memDC, oldFont)
		procDeleteObject.Call(font)
		procDeleteObject.Call(smallFont)
	}()

	y := popupPadding
	if header != "" {
		procSelectObject.Call(memDC, smallFont)
		procSetTextColor.Call(memDC, mutedColor)
		hRect := winRect{Left: 10, Top: y, Right: w - 10, Bottom: y + popupHeaderH}
		drawUTF16Text(memDC, header, &hRect, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
		y += popupHeaderH
		procSelectObject.Call(memDC, font)
	}

	if len(tabs) > 0 {
		procSelectObject.Call(memDC, smallFont)
		tabW := (w - 8) / int32(len(tabs))
		if tabW < 20 {
			tabW = 20
		}
		for ti, tName := range tabs {
			tx := 4 + int32(ti)*tabW
			tr := winRect{Left: tx + 1, Top: y + 2, Right: tx + tabW - 1, Bottom: y + popupTabsH - 2}
			if ti == activeTab {
				procFillRect.Call(memDC, uintptr(unsafe.Pointer(&tr)), selBrush)
				procSetTextColor.Call(memDC, textColor)
			} else {
				procFillRect.Call(memDC, uintptr(unsafe.Pointer(&tr)), tabBrush)
				procSetTextColor.Call(memDC, mutedColor)
			}
			// dtCenter = 0x00000001
			drawUTF16Text(memDC, tName, &tr, 0x00000001|dtVCenter|dtSingleLine|dtEndEllipsis)
		}
		y += popupTabsH
		procSelectObject.Call(memDC, font)
	}

	if len(items) == 0 {
		procSelectObject.Call(memDC, smallFont)
		procSetTextColor.Call(memDC, mutedColor)
		emptyRect := winRect{Left: 12, Top: y, Right: w - 12, Bottom: y + popupRowH}
		drawUTF16Text(memDC, "Sin coincidencias en esta categoría (← / →)", &emptyRect, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)
		procSelectObject.Call(memDC, font)
	}

	for i, item := range items {
		rowRect := winRect{Left: 4, Top: y, Right: w - 4, Bottom: y + popupRowH}
		if i == selected {
			procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rowRect)), selBrush)
		}

		// Index hint 1..9
		if i < 9 {
			procSelectObject.Call(memDC, smallFont)
			procSetTextColor.Call(memDC, mutedColor)
			idxRect := winRect{Left: 10, Top: y, Right: 28, Bottom: y + popupRowH}
			drawUTF16Text(memDC, fmt.Sprintf("%d", i+1), &idxRect, dtLeft|dtVCenter|dtSingleLine)
			procSelectObject.Call(memDC, font)
		}

		// Main text
		procSetTextColor.Call(memDC, textColor)
		rightLimit := w - 10
		if item.Badge != "" {
			rightLimit = w - 76
		}
		txtRect := winRect{Left: 30, Top: y, Right: rightLimit, Bottom: y + popupRowH}
		drawUTF16Text(memDC, item.Label, &txtRect, dtLeft|dtVCenter|dtSingleLine|dtEndEllipsis)

		if item.Badge != "" {
			procSelectObject.Call(memDC, smallFont)
			procSetTextColor.Call(memDC, mutedColor)
			bRect := winRect{Left: w - 74, Top: y, Right: w - 10, Bottom: y + popupRowH}
			drawUTF16Text(memDC, item.Badge, &bRect, dtRight|dtVCenter|dtSingleLine)
			procSelectObject.Call(memDC, font)
		}
		y += popupRowH
	}

	procBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), memDC, 0, 0, srcCopy)
}

func drawUTF16Text(hdc uintptr, text string, rc *winRect, flags uint32) {
	u16, err := windows.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return
	}
	procDrawTextW.Call(
		hdc,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(rc)),
		uintptr(flags),
	)
}
