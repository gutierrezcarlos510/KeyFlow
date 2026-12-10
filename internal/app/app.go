//go:build windows

package app

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"

	"github.com/local/keyflow/internal/autocomplete"
	"github.com/local/keyflow/internal/config"
	"github.com/local/keyflow/internal/expander"
	"github.com/local/keyflow/internal/macro"
	"github.com/local/keyflow/internal/storage"
	"github.com/local/keyflow/internal/win32"
)

// Diagnostics exposes live hook/window/caret telemetry in the settings UI.
type Diagnostics struct {
	LastProcess     string `json:"lastProcess"`
	LastWindowTitle string `json:"lastWindowTitle"`
	LastCaretMethod string `json:"lastCaretMethod"`
	LastCaretX      int32  `json:"lastCaretX"`
	LastCaretY      int32  `json:"lastCaretY"`
	LastAction      string `json:"lastAction"`
	HookActive      bool   `json:"hookActive"`
}

// StatusInfo summarizes runtime state for the frontend header.
type StatusInfo struct {
	Paused           bool        `json:"paused"`
	Portable         bool        `json:"portable"`
	StartedMinimized bool        `json:"startedMinimized"`
	DataDir          string      `json:"dataDir"`
	SnippetCount  int         `json:"snippetCount"`
	WordlistCount int         `json:"wordlistCount"`
	LearnedCount  int         `json:"learnedCount"`
	Diagnostics   Diagnostics `json:"diagnostics"`
}

type pendingSelection struct {
	match  expander.MatchResult
	active bool
}

// App coordinates SQLite storage, text engines, native Win32 services, and Wails UI.
type App struct {
	ctx       context.Context
	portable  bool
	minimized bool
	dataDir   string
	mutexH    windows.Handle

	store    *storage.Store
	expander *expander.Engine
	auto     *autocomplete.Engine
	hook     *win32.InputHook
	popup    *win32.PopupWindow
	tray     *win32.TrayController

	mu                sync.RWMutex
	settings          config.Settings
	paused            atomic.Bool
	autoSeq           atomic.Uint64
	pendingSel        pendingSelection
	lastPrefix        string
	quickMenuFull     string
	quickMenuQuery    string
	quickMenuCategory string
	quickMenuSnippets map[string]expander.Snippet
	lastActiveWin     win32.ActiveWindowInfo
	diag              Diagnostics
}

// New constructs the KeyFlow application controller.
func New(dataDir string, portable, minimized bool, mutexH windows.Handle, showMsgID uint32, store *storage.Store) (*App, error) {
	cfg, err := store.GetSettings()
	if err != nil {
		return nil, err
	}
	cfg.StartWithWindows = win32.IsStartupRegistered()

	snippets, err := store.ListSnippets()
	if err != nil {
		return nil, err
	}

	words, err := store.LoadActiveWords(cfg.LearnThreshold)
	if err != nil {
		return nil, err
	}

	a := &App{
		portable:  portable,
		minimized: minimized,
		dataDir:   dataDir,
		mutexH:    mutexH,
		store:     store,
		expander:  expander.NewEngine(cfg, snippets),
		auto:      autocomplete.NewEngine(),
		settings:  cfg,
	}
	a.auto.Load(words, cfg.NormalizeAccents)

	a.tray = win32.NewTrayController(showMsgID, win32.TrayCallbacks{
		OnShowManager: a.ShowManagerWindow,
		OnTogglePause: func() { _ = a.TogglePause() },
		OnToggleAuto:  a.toggleAutoCompleteFromTray,
		OnQuit:        a.Quit,
		IsPaused:      func() bool { return a.paused.Load() },
		IsAutoEnabled: func() bool {
			a.mu.RLock()
			defer a.mu.RUnlock()
			return a.settings.AutoCompleteEnabled
		},
	})

	popup, err := win32.NewPopupWindow(cfg.Theme == "dark", a.onPopupAccept, a.onPopupTabChange, a.tray)
	if err != nil {
		return nil, err
	}
	a.popup = popup

	a.hook = win32.NewInputHook(win32.HookCallbacks{
		OnChar:        a.onChar,
		OnSpecialKey:  a.onSpecialKey,
		OnMouseClick:  a.onMouseClick,
		OnPauseHotkey: func() { _ = a.TogglePause() },
	}, cfg.PauseHotkey)

	return a, nil
}

// Startup is invoked by Wails when the UI runtime is ready.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.mu.RLock()
	theme := a.settings.Theme
	a.mu.RUnlock()
	applyWindowTheme(ctx, theme)

	if err := a.hook.Start(); err != nil {
		a.mu.Lock()
		a.diag.LastAction = fmt.Sprintf("Error iniciando hook: %v", err)
		a.mu.Unlock()
	} else {
		a.mu.Lock()
		a.diag.HookActive = true
		a.mu.Unlock()
	}
	if a.minimized {
		wailsRuntime.WindowHide(ctx)
	}
}

// Shutdown releases native hooks, popup/tray windows, SQLite, and single-instance mutex.
func (a *App) Shutdown(ctx context.Context) {
	if a.hook != nil {
		a.hook.Stop()
	}
	if a.popup != nil {
		a.popup.Close()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
	if a.mutexH != 0 {
		_ = windows.CloseHandle(a.mutexH)
		a.mutexH = 0
	}
}

// ShowManagerWindow restores and focuses the Wails configuration window.
func (a *App) ShowManagerWindow() {
	if a.ctx == nil {
		return
	}
	wailsRuntime.WindowShow(a.ctx)
	wailsRuntime.WindowUnminimise(a.ctx)
}

// Quit cleanly terminates the application from the tray menu.
func (a *App) Quit() {
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

// TogglePause switches global expansion and autocomplete pause state.
func (a *App) TogglePause() bool {
	next := !a.paused.Load()
	a.paused.Store(next)
	if next {
		a.expander.ResetBuffer()
		a.popup.Hide()
	}
	a.tray.UpdateStatus(next)
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "keyflow:status-changed", a.GetStatus())
	}
	return next
}

func (a *App) toggleAutoCompleteFromTray() {
	a.mu.Lock()
	cfg := a.settings
	cfg.AutoCompleteEnabled = !cfg.AutoCompleteEnabled
	a.settings = cfg
	a.mu.Unlock()
	_ = a.store.SaveSettings(cfg)
	a.expander.SetSettings(cfg)
	if !cfg.AutoCompleteEnabled {
		a.popup.Hide()
	}
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "keyflow:status-changed", a.GetStatus())
	}
}

func (a *App) onMouseClick() {
	a.autoSeq.Add(1)
	a.expander.ResetBuffer()
	a.mu.Lock()
	a.pendingSel = pendingSelection{}
	a.mu.Unlock()
	a.popup.Hide()
}

func (a *App) onSpecialKey(vk uint16, active win32.ActiveWindowInfo) bool {
	a.recordActiveWindow(active)
	if a.paused.Load() {
		return false
	}

	// If popup is visible, handle navigation/acceptance/cancel first.
	if a.popup.IsVisible() {
		a.mu.RLock()
		cfg := a.settings
		qmQuery := a.quickMenuQuery
		a.mu.RUnlock()

		mode := a.popup.Mode()
		switch vk {
		case win32.VKLeft:
			if mode == win32.PopupModeQuickMenu && cfg.QuickMenuCategoryFilter {
				if tab, ok := a.popup.MoveTab(-1); ok {
					go a.onPopupTabChange(tab)
					return true
				}
			}
		case win32.VKRight:
			if mode == win32.PopupModeQuickMenu && cfg.QuickMenuCategoryFilter {
				if tab, ok := a.popup.MoveTab(1); ok {
					go a.onPopupTabChange(tab)
					return true
				}
			}
		case win32.VKDown:
			a.popup.MoveSelection(1)
			return true
		case win32.VKUp:
			a.popup.MoveSelection(-1)
			return true
		case win32.VKEscape:
			a.mu.Lock()
			a.pendingSel = pendingSelection{}
			a.quickMenuFull = ""
			a.quickMenuQuery = ""
			a.mu.Unlock()
			a.popup.Hide()
			return true
		case win32.VKTab:
			if mode == win32.PopupModeSelect || mode == win32.PopupModeQuickMenu || cfg.AcceptTab {
				if item, m, ok := a.popup.AcceptSelected(); ok {
					go a.onPopupAccept(item, m)
					return true
				}
			}
		case win32.VKReturn:
			if mode == win32.PopupModeSelect || mode == win32.PopupModeQuickMenu || cfg.AcceptEnter {
				if item, m, ok := a.popup.AcceptSelected(); ok {
					go a.onPopupAccept(item, m)
					return true
				}
			}
		default:
			allowDigit := mode == win32.PopupModeSelect ||
				(mode == win32.PopupModeQuickMenu && qmQuery == "") ||
				(mode == win32.PopupModeAutoComplete && cfg.AcceptNumbers)
			if vk >= '1' && vk <= '9' && allowDigit {
				if item, m, ok := a.popup.AcceptIndex(int(vk - '1')); ok {
					go a.onPopupAccept(item, m)
					return true
				}
			}
		}
	}

	switch vk {
	case win32.VKBack:
		a.expander.Backspace()
		if !a.tryRefreshQuickMenu(active) {
			a.refreshAutoCompleteAsync(active)
		}
		return false
	case win32.VKSpace, win32.VKTab, win32.VKReturn:
		a.autoSeq.Add(1)
		a.clearQuickMenuState()
		a.popup.Hide()
		prevWord := a.expander.CurrentWord()

		var key rune
		switch vk {
		case win32.VKSpace:
			key = ' '
		case win32.VKTab:
			key = '\t'
		case win32.VKReturn:
			key = '\n'
		}

		res := a.expander.ProcessSpecialKey(key, active.ProcessName)
		if res.Matched {
			go a.handleMatchedSnippet(res, active)
			return res.SuppressKey
		}
		a.maybeLearnWordAsync(prevWord)
		return false
	default:
		// Navigation / Escape / Ctrl shortcuts reset buffer and hide popup.
		a.autoSeq.Add(1)
		a.expander.ResetBuffer()
		a.clearQuickMenuState()
		a.mu.Lock()
		a.pendingSel = pendingSelection{}
		a.mu.Unlock()
		a.popup.Hide()
		return false
	}
}

func (a *App) onChar(r rune, active win32.ActiveWindowInfo) bool {
	a.recordActiveWindow(active)
	if a.paused.Load() {
		return false
	}

	// Capture trailing word before delimiter if r is a delimiter.
	prevWord := a.expander.CurrentWord()
	res := a.expander.ProcessRune(r, active.ProcessName)
	if res.Matched {
		a.autoSeq.Add(1)
		a.clearQuickMenuState()
		a.popup.Hide()
		go a.handleMatchedSnippet(res, active)
		return res.SuppressKey
	}

	if a.tryRefreshQuickMenu(active) {
		return false
	}

	if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
		a.autoSeq.Add(1)
		a.popup.Hide()
		a.maybeLearnWordAsync(prevWord)
		return false
	}

	a.refreshAutoCompleteAsync(active)
	return false
}

func (a *App) handleMatchedSnippet(res expander.MatchResult, active win32.ActiveWindowInfo) {
	a.mu.RLock()
	cfg := a.settings
	a.mu.RUnlock()

	// Support explicit snippet-level Options list or {{select:...}} macro.
	if len(res.Snippet.Options) > 0 {
		items := make([]win32.PopupItem, 0, len(res.Snippet.Options))
		for _, opt := range res.Snippet.Options {
			items = append(items, win32.PopupItem{Label: opt, Value: opt})
		}
		a.showSelectPopup(res, items, active)
		return
	}

	eval := macro.Evaluate(res.Snippet.Content, macro.EvalOptions{
		Now:       time.Now(),
		Clipboard: win32.ReadClipboardText,
	})
	if len(eval.Options) > 0 {
		items := make([]win32.PopupItem, 0, len(eval.Options))
		for _, opt := range eval.Options {
			items = append(items, win32.PopupItem{Label: opt, Value: opt})
		}
		a.showSelectPopup(res, items, active)
		return
	}

	finalText := expander.ApplyCase(eval.Text, res.TypedTrigger, res.Snippet.CaseMode)
	a.performInjection(res, finalText, eval.CursorBack, cfg, active)
}

func (a *App) showSelectPopup(res expander.MatchResult, items []win32.PopupItem, active win32.ActiveWindowInfo) {
	a.mu.Lock()
	a.pendingSel = pendingSelection{match: res, active: true}
	a.lastActiveWin = active
	a.mu.Unlock()

	pos := win32.GetCaretPosition(active)
	a.recordCaretDiag(pos, fmt.Sprintf("Menú de opciones para '%s'", res.Snippet.Trigger))
	a.popup.Show(win32.PopupModeSelect, "Elegir opción (↑/↓, Enter/1-9, Esc)", items, pos)
}

func (a *App) onPopupAccept(item win32.PopupItem, mode win32.PopupMode) {
	a.mu.RLock()
	cfg := a.settings
	active := a.lastActiveWin
	a.mu.RUnlock()

	if mode == win32.PopupModeQuickMenu {
		a.mu.Lock()
		sn, ok := a.quickMenuSnippets[item.Value]
		fullTyped := a.quickMenuFull
		a.quickMenuFull = ""
		a.quickMenuQuery = ""
		a.quickMenuSnippets = nil
		a.mu.Unlock()
		if !ok || fullTyped == "" {
			return
		}
		a.expander.ResetBuffer()
		res := expander.MatchResult{
			Matched:        true,
			Snippet:        sn,
			TypedTrigger:   sn.Trigger,
			BackspaceCount: utf8.RuneCountInString(fullTyped),
			Delimiter:      0,
		}
		a.handleMatchedSnippet(res, active)
		return
	}

	if mode == win32.PopupModeSelect {
		a.mu.Lock()
		pend := a.pendingSel
		a.pendingSel = pendingSelection{}
		a.mu.Unlock()
		if !pend.active {
			return
		}
		res := pend.match
		var eval macro.EvalResult
		if len(res.Snippet.Options) > 0 {
			eval = macro.Evaluate(item.Value, macro.EvalOptions{
				Now:       time.Now(),
				Clipboard: win32.ReadClipboardText,
			})
		} else {
			eval = macro.Evaluate(res.Snippet.Content, macro.EvalOptions{
				Now:            time.Now(),
				Clipboard:      win32.ReadClipboardText,
				SelectedOption: item.Value,
			})
		}
		finalText := expander.ApplyCase(eval.Text, res.TypedTrigger, res.Snippet.CaseMode)
		a.performInjection(res, finalText, eval.CursorBack, cfg, active)
		return
	}

	// Auto Complete acceptance
	a.mu.RLock()
	prefix := a.lastPrefix
	a.mu.RUnlock()
	if prefix == "" {
		return
	}
	a.expander.ResetBuffer()

	var delim rune
	if cfg.AppendSpaceOnAccept {
		delim = ' '
	}
	win32.InjectExpansion(win32.InjectOptions{
		BackspaceCount:     utf8.RuneCountInString(prefix),
		Text:               item.Value,
		Delimiter:          delim,
		KeepDelimiter:      cfg.AppendSpaceOnAccept,
		ClipboardThreshold: cfg.ClipboardThreshold,
		KeyDelayMs:         cfg.KeyDelayMs,
		PasteDelayMs:       cfg.PasteDelayMs,
	})
	a.mu.Lock()
	a.diag.LastAction = fmt.Sprintf("Auto Complete: '%s' -> '%s'", prefix, item.Value)
	a.mu.Unlock()
}

func (a *App) performInjection(res expander.MatchResult, finalText string, cursorBack int, cfg config.Settings, active win32.ActiveWindowInfo) {
	if absPath := a.resolveAttachmentPath(res.Snippet.AttachmentPath); absPath != "" &&
		(res.Snippet.AttachmentAnyApp || win32.IsWhatsAppWindow(active)) {
		win32.InjectAttachmentWithCaption(win32.AttachmentInjectOptions{
			BackspaceCount:     res.BackspaceCount,
			FilePath:           absPath,
			Caption:            finalText,
			Delimiter:          res.Delimiter,
			KeepDelimiter:      cfg.KeepDelimiter,
			CursorBack:         cursorBack,
			ClipboardThreshold: cfg.ClipboardThreshold,
			KeyDelayMs:         cfg.KeyDelayMs,
			PasteDelayMs:       cfg.PasteDelayMs,
			CaptionDelayMs:     cfg.AttachmentCaptionDelayMs,
			AutoSendEnter:      res.Snippet.AutoSendEnter,
		})
	} else {
		win32.InjectExpansion(win32.InjectOptions{
			BackspaceCount:     res.BackspaceCount,
			Text:               finalText,
			Delimiter:          res.Delimiter,
			KeepDelimiter:      cfg.KeepDelimiter,
			CursorBack:         cursorBack,
			ClipboardThreshold: cfg.ClipboardThreshold,
			KeyDelayMs:         cfg.KeyDelayMs,
			PasteDelayMs:       cfg.PasteDelayMs,
		})
	}
	_ = a.store.IncrementSnippetUsage(res.Snippet.ID)
	a.mu.Lock()
	a.diag.LastAction = fmt.Sprintf("Expansión: '%s'", res.Snippet.Trigger)
	a.mu.Unlock()
}

func (a *App) clearQuickMenuState() {
	a.mu.Lock()
	a.quickMenuFull = ""
	a.quickMenuQuery = ""
	a.quickMenuCategory = ""
	a.quickMenuSnippets = nil
	a.mu.Unlock()
}

func (a *App) onPopupTabChange(tab string) {
	a.mu.Lock()
	a.quickMenuCategory = tab
	active := a.lastActiveWin
	a.mu.Unlock()
	_ = a.tryRefreshQuickMenu(active)
}

func (a *App) tryRefreshQuickMenu(active win32.ActiveWindowInfo) bool {
	a.mu.RLock()
	cfg := a.settings
	curCat := a.quickMenuCategory
	a.mu.RUnlock()
	if !cfg.QuickMenuEnabled || cfg.QuickMenuPrefix == "" {
		return false
	}

	query, fullTyped, ok := a.expander.QuickMenuQuery(cfg.QuickMenuPrefix)
	if !ok {
		if a.popup.IsVisible() && a.popup.Mode() == win32.PopupModeQuickMenu {
			a.clearQuickMenuState()
			a.popup.Hide()
		}
		return false
	}

	var tabs []string
	activeTabIdx := 0
	if cfg.QuickMenuCategoryFilter {
		tabs = a.expander.Categories(active.ProcessName)
		if curCat == "" {
			curCat = "Todas"
		}
		for i, c := range tabs {
			if strings.EqualFold(c, curCat) {
				activeTabIdx = i
				curCat = c
				break
			}
		}
	} else {
		curCat = "Todas"
	}

	matches := a.expander.SearchSnippets(query, curCat, active.ProcessName, 9)
	items := make([]win32.PopupItem, 0, len(matches))
	byID := make(map[string]expander.Snippet, len(matches))
	for _, sn := range matches {
		idStr := strconv.FormatInt(sn.ID, 10)
		byID[idStr] = sn
		label := sn.Trigger
		if sn.Description != "" {
			label = sn.Trigger + " — " + sn.Description
		}
		badge := sn.Category
		if sn.AttachmentPath != "" {
			if isImageExt(sn.AttachmentPath) {
				badge = "IMG"
			} else {
				badge = "FILE"
			}
		}
		items = append(items, win32.PopupItem{
			Label: label,
			Badge: badge,
			Value: idStr,
		})
	}

	a.mu.Lock()
	a.quickMenuFull = fullTyped
	a.quickMenuQuery = query
	a.quickMenuCategory = curCat
	a.quickMenuSnippets = byID
	a.lastActiveWin = active
	a.mu.Unlock()

	seq := a.autoSeq.Add(1)
	if len(items) == 0 && len(tabs) == 0 {
		a.popup.Hide()
		return true
	}

	header := fmt.Sprintf("Respuestas rápidas (%s)", cfg.QuickMenuPrefix)
	if query != "" {
		header = fmt.Sprintf("Respuestas rápidas (%s%s)", cfg.QuickMenuPrefix, query)
	}
	go func() {
		pos := win32.GetCaretPosition(active)
		if a.autoSeq.Load() != seq || a.paused.Load() {
			return
		}
		a.recordCaretDiag(pos, fmt.Sprintf("Menú rápido '%s' (%d)", fullTyped, len(items)))
		a.popup.ShowWithTabs(win32.PopupModeQuickMenu, header, tabs, activeTabIdx, items, pos)
	}()
	return true
}

func (a *App) resolveAttachmentPath(stored string) string {
	p := strings.TrimSpace(stored)
	if p == "" {
		return ""
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(a.dataDir, p)
	}
	info, err := os.Stat(p)
	if err != nil || info.IsDir() {
		return ""
	}
	return p
}

func isImageExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp":
		return true
	default:
		return false
	}
}

func (a *App) refreshAutoCompleteAsync(active win32.ActiveWindowInfo) {
	a.mu.RLock()
	cfg := a.settings
	a.mu.RUnlock()
	if !cfg.AutoCompleteEnabled {
		return
	}

	prefix := a.expander.CurrentWord()
	if utf8.RuneCountInString(prefix) < cfg.MinPrefixLength {
		a.autoSeq.Add(1)
		a.popup.Hide()
		return
	}

	suggestions := a.auto.Suggest(prefix, cfg.MaxSuggestions, cfg.NormalizeAccents)
	if len(suggestions) == 0 {
		a.autoSeq.Add(1)
		a.popup.Hide()
		return
	}

	seq := a.autoSeq.Add(1)
	go func() {
		pos := win32.GetCaretPosition(active)
		if a.autoSeq.Load() != seq || a.paused.Load() {
			return
		}
		items := make([]win32.PopupItem, 0, len(suggestions))
		for _, sug := range suggestions {
			badge := ""
			if sug.Learned {
				badge = "aprendida"
			}
			items = append(items, win32.PopupItem{
				Label: sug.Display,
				Badge: badge,
				Value: sug.Display,
			})
		}
		a.mu.Lock()
		a.lastPrefix = prefix
		a.mu.Unlock()
		a.recordCaretDiag(pos, fmt.Sprintf("Sugerencias para '%s' (%d)", prefix, len(items)))
		a.popup.Show(win32.PopupModeAutoComplete, "", items, pos)
	}()
}

func (a *App) maybeLearnWordAsync(word string) {
	a.mu.RLock()
	cfg := a.settings
	a.mu.RUnlock()
	if !cfg.LearnEnabled || !autocomplete.ShouldLearn(word, cfg.LearnMinLength) {
		return
	}
	go func() {
		freq, err := a.store.RecordLearnedWord(word)
		if err != nil {
			return
		}
		if int(freq) >= cfg.LearnThreshold {
			a.auto.UpsertWord(autocomplete.WordEntry{
				Word:      word,
				Frequency: freq,
				Priority:  5,
				Learned:   true,
			}, cfg.NormalizeAccents)
		}
	}()
}

func (a *App) recordActiveWindow(active win32.ActiveWindowInfo) {
	if active.ProcessName == "" {
		return
	}
	a.mu.Lock()
	a.diag.LastProcess = active.ProcessName
	a.diag.LastWindowTitle = active.Title
	a.mu.Unlock()
}

func (a *App) recordCaretDiag(pos win32.CaretPos, action string) {
	a.mu.Lock()
	a.diag.LastCaretMethod = pos.Method
	a.diag.LastCaretX = pos.X
	a.diag.LastCaretY = pos.Y
	a.diag.LastAction = action
	a.mu.Unlock()
}

// --- Bindings exposed to the Wails v2 React frontend ---

func (a *App) GetStatus() StatusInfo {
	snippets, _ := a.store.ListSnippets()
	wordlists, _ := a.store.ListWordlists()
	learned, _ := a.store.ListLearnedWords()
	a.mu.RLock()
	diag := a.diag
	a.mu.RUnlock()
	return StatusInfo{
		Paused:           a.paused.Load(),
		Portable:         a.portable,
		StartedMinimized: a.minimized,
		DataDir:          a.dataDir,
		SnippetCount:  len(snippets),
		WordlistCount: len(wordlists),
		LearnedCount:  len(learned),
		Diagnostics:   diag,
	}
}

func (a *App) GetDiagnostics() Diagnostics {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.diag
}

func (a *App) ListSnippets() ([]expander.Snippet, error) {
	return a.store.ListSnippets()
}

func (a *App) SaveSnippet(sn expander.Snippet) (expander.Snippet, error) {
	saved, err := a.store.SaveSnippet(sn)
	if err != nil {
		return saved, err
	}
	all, err := a.store.ListSnippets()
	if err == nil {
		a.expander.SetSnippets(all)
	}
	return saved, nil
}

func (a *App) DeleteSnippet(id int64) error {
	if err := a.store.DeleteSnippet(id); err != nil {
		return err
	}
	all, err := a.store.ListSnippets()
	if err == nil {
		a.expander.SetSnippets(all)
	}
	return nil
}

func (a *App) PreviewMacro(template string) macro.EvalResult {
	return macro.Evaluate(template, macro.EvalOptions{
		Now:       time.Now(),
		Clipboard: win32.ReadClipboardText,
	})
}

func (a *App) ListWordlists() ([]storage.Wordlist, error) {
	return a.store.ListWordlists()
}

func (a *App) SetWordlistEnabled(id int64, enabled bool) error {
	if err := a.store.SetWordlistEnabled(id, enabled); err != nil {
		return err
	}
	return a.reloadTrie()
}

func (a *App) DeleteWordlist(id int64) error {
	if err := a.store.DeleteWordlist(id); err != nil {
		return err
	}
	return a.reloadTrie()
}

func (a *App) ImportWordlistDialog() (int, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Importar diccionario (.txt)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Listas de palabras (*.txt)", Pattern: "*.txt"},
		},
	})
	if err != nil || path == "" {
		return 0, err
	}
	count, err := a.store.ImportWordlistFile(path, "", "custom")
	if err != nil {
		return 0, err
	}
	_ = a.reloadTrie()
	return count, nil
}

func (a *App) ImportFKPDialog() (int, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Importar frases personales (.fkp)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Archivos de frases (*.fkp)", Pattern: "*.fkp"},
		},
	})
	if err != nil || path == "" {
		return 0, err
	}
	count, err := a.store.ImportFKPFile(path, "")
	if err != nil {
		return 0, err
	}
	if all, err := a.store.ListSnippets(); err == nil {
		a.expander.SetSnippets(all)
	}
	return count, nil
}

func (a *App) ListLearnedWords() ([]storage.LearnedWord, error) {
	return a.store.ListLearnedWords()
}

func (a *App) DeleteLearnedWord(word string) error {
	if err := a.store.DeleteLearnedWord(word); err != nil {
		return err
	}
	return a.reloadTrie()
}

func (a *App) GetSettings() config.Settings {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.settings
}

func (a *App) UpdateSettings(cfg config.Settings) error {
	if cfg.MinPrefixLength < 1 {
		cfg.MinPrefixLength = 1
	}
	if cfg.MaxSuggestions < 1 {
		cfg.MaxSuggestions = 1
	}
	if cfg.MaxSuggestions > 9 {
		cfg.MaxSuggestions = 9
	}
	if strings.TrimSpace(cfg.PauseHotkey) == "" {
		cfg.PauseHotkey = "Ctrl+Alt+P"
	}
	if strings.TrimSpace(cfg.QuickMenuPrefix) == "" {
		cfg.QuickMenuPrefix = ".."
	}
	if cfg.AttachmentCaptionDelayMs <= 0 {
		cfg.AttachmentCaptionDelayMs = 600
	}

	if err := win32.SetStartupWithWindows(cfg.StartWithWindows, a.portable); err != nil {
		return err
	}
	if err := a.store.SaveSettings(cfg); err != nil {
		return err
	}

	a.mu.Lock()
	prevNorm := a.settings.NormalizeAccents
	prevThresh := a.settings.LearnThreshold
	a.settings = cfg
	a.mu.Unlock()

	a.expander.SetSettings(cfg)
	a.hook.SetPauseHotkey(cfg.PauseHotkey)
	a.popup.SetDark(cfg.Theme == "dark")
	if a.ctx != nil {
		applyWindowTheme(a.ctx, cfg.Theme)
	}

	if prevNorm != cfg.NormalizeAccents || prevThresh != cfg.LearnThreshold {
		_ = a.reloadTrie()
	}
	return nil
}

func (a *App) ExportBackupDialog() (string, error) {
	path, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "Exportar respaldo KeyFlow (con adjuntos)",
		DefaultFilename: "keyflow-backup.zip",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Respaldo portable ZIP (*.zip)", Pattern: "*.zip"},
		},
	})
	if err != nil || path == "" {
		return "", err
	}
	data, err := a.store.ExportZipBackup(a.dataDir)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) ImportBackupDialog() (int, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Importar respaldo KeyFlow (.zip o .json)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Respaldo KeyFlow (*.zip, *.json)", Pattern: "*.zip;*.json"},
		},
	})
	if err != nil || path == "" {
		return 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	count, err := a.store.ImportBackupAuto(data, a.dataDir)
	if err != nil {
		return 0, err
	}
	if cfg, err := a.store.GetSettings(); err == nil {
		_ = a.UpdateSettings(cfg)
	}
	if all, err := a.store.ListSnippets(); err == nil {
		a.expander.SetSnippets(all)
	}
	_ = a.reloadTrie()
	return count, nil
}

// PickAttachmentDialog lets the user choose an image or file, copies it into
// <dataDir>/media/, and returns the portable relative path.
func (a *App) PickAttachmentDialog() (string, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Seleccionar imagen o archivo adjunto",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Imágenes y documentos", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.gif;*.pdf;*.docx;*.xlsx;*.txt"},
			{DisplayName: "Todos los archivos (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return "", err
	}

	mediaDir := filepath.Join(a.dataDir, "media")
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		return "", err
	}
	base := filepath.Base(path)
	targetName := fmt.Sprintf("%d_%s", time.Now().UnixMilli(), base)
	dstPath := filepath.Join(mediaDir, targetName)

	src, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return "", err
	}
	if err := dst.Close(); err != nil {
		return "", err
	}
	return filepath.ToSlash(filepath.Join("media", targetName)), nil
}

// GetAttachmentPreview returns a base64 data URI for image attachments so the
// WhatsApp builder preview renders the real image safely.
func (a *App) GetAttachmentPreview(relPath string) (string, error) {
	abs := a.resolveAttachmentPath(relPath)
	if abs == "" {
		return "", nil
	}
	ext := strings.ToLower(filepath.Ext(abs))
	var mimeType string
	switch ext {
	case ".png":
		mimeType = "image/png"
	case ".jpg", ".jpeg":
		mimeType = "image/jpeg"
	case ".webp":
		mimeType = "image/webp"
	case ".gif":
		mimeType = "image/gif"
	case ".bmp":
		mimeType = "image/bmp"
	default:
		return "", nil
	}
	info, err := os.Stat(abs)
	if err != nil || info.Size() > 8*1024*1024 {
		return "", err
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(raw), nil
}

// InstallStreamingPack adds a realistic set of Streaming business templates
// (Netflix, Disney+, HBO Max, Prime Video) without duplicating existing triggers.
func (a *App) InstallStreamingPack() (int, error) {
	existing, err := a.store.ListSnippets()
	if err != nil {
		return 0, err
	}
	seen := make(map[string]bool, len(existing))
	for _, s := range existing {
		seen[strings.ToLower(strings.TrimSpace(s.Trigger))] = true
	}

	pack := streamingStarterSnippets()
	inserted := 0
	for _, sn := range pack {
		key := strings.ToLower(sn.Trigger)
		if seen[key] {
			continue
		}
		if _, err := a.store.SaveSnippet(sn); err != nil {
			return inserted, err
		}
		seen[key] = true
		inserted++
	}

	if inserted > 0 {
		if all, err := a.store.ListSnippets(); err == nil {
			a.expander.SetSnippets(all)
		}
	}
	return inserted, nil
}

func applyWindowTheme(ctx context.Context, theme string) {
	if ctx == nil {
		return
	}
	if theme == "light" {
		wailsRuntime.WindowSetLightTheme(ctx)
	} else {
		wailsRuntime.WindowSetDarkTheme(ctx)
	}
}

func streamingStarterSnippets() []expander.Snippet {
	return []expander.Snippet{
		{
			Trigger:       "bienvenida",
			Description:   "Saludo inicial y plataformas disponibles",
			Category:      "Streaming",
			Content:       "👋 ¡Hola {{cursor}}! Bienvenido a *StreamPlus*.\n\nContamos con cuentas garantizadas y entrega inmediata:\n- 🎬 *Netflix* 4K UHD\n- 🏰 *Disney+* Premium\n- 🟣 *Max (HBO)*\n- 📦 *Prime Video*\n\n¿Qué plataforma o combo te gustaría activar hoy?",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseSmart,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
		{
			Trigger:       "promo",
			Description:   "Oferta combo con imagen promocional",
			Category:      "Streaming",
			Content:       "🔥 *PROMO COMBO DEL DÍA* ({{date:DD/MM/YYYY}})\n\nLleva *Netflix + Disney+ + Prime Video* con descuento especial por 30 días.\n✅ Activación inmediata\n✅ Soporte técnico incluido\n\n_Escríbeme *QUIERO EL COMBO* para enviarte los datos de pago._ 👇",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseInsensitive,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
		{
			Trigger:       "precios",
			Description:   "Catálogo rápido de precios por pantalla",
			Category:      "Streaming",
			Content:       "📺 *LISTA DE PRECIOS ACTUALIZADA*\n\n- *Netflix (1 perfil):* $4.50 / mes\n- *Disney+:* $3.50 / mes\n- *Max (HBO):* $3.50 / mes\n- *Prime Video:* $3.00 / mes\n- *Combo 2 plataformas:* $7.00 / mes\n\n> Todos los planes incluyen garantía total durante los 30 días.\n¿Cuál te reservo, {{cursor}}?",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseInsensitive,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
		{
			Trigger:       "pagos",
			Description:   "Selector de método de pago + fecha",
			Category:      "Streaming",
			Content:       "💳 *DATOS DE PAGO* ({{date:DD/MM/YYYY}})\n\nMétodo seleccionado: *{{select:Transferencia Bancaria|Pago Móvil / QR|Binance Pay (USDT)|PayPal}}*\n\nUna vez realizado el pago, envíanos la captura por este chat para activar tu cuenta de inmediato. ✅",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseInsensitive,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
		{
			Trigger:       "entrega",
			Description:   "Entrega de acceso usando portapapeles y cursor",
			Category:      "Streaming",
			Content:       "🎉 *¡TU CUENTA ESTÁ ACTIVA!* ({{date:DD/MM/YYYY}} - {{time:HH:mm}})\n\n🔑 *Datos de acceso:*\n```{{clipboard}}```\n\n👤 *Perfil asignado:* {{cursor}}\n\n⚠️ *Reglas de uso:*\n- No cambiar contraseña ni correo\n- Usar únicamente el perfil asignado\n\n¡Disfrútalo! 🍿",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseInsensitive,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
		{
			Trigger:       "instalar",
			Description:   "Guía rápida de instalación en Smart TV / Celular",
			Category:      "Streaming",
			Content:       "📲 *GUÍA DE INSTALACIÓN — {{select:Netflix|Disney+|Max (HBO)|Prime Video}}*\n\n1. Descarga la app oficial en tu Smart TV, TV Box o celular.\n2. Selecciona *Iniciar sesión* e ingresa el correo y clave entregados.\n3. Si el TV te muestra un código en pantalla, envíanos una foto aquí para autorizarlo.\n\n¿Pudiste ingresar bien?",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseInsensitive,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
		{
			Trigger:       "soporte",
			Description:   "Plantilla para recibir reporte de error técnico",
			Category:      "Streaming",
			Content:       "🛠️ *REPORTE DE SOPORTE TÉCNICO*\n\nPara ayudarte rápido, por favor respóndenos con:\n1. *Plataforma:* {{select:Netflix|Disney+|Max (HBO)|Prime Video}}\n2. *Dispositivo:* (Smart TV / Celular / PC)\n3. *Correo de la cuenta:* {{cursor}}\n4. *Foto del error* en pantalla 📸\n\nNuestro equipo revisa tu caso de inmediato. ⏱️",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseInsensitive,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
		{
			Trigger:       "renovar",
			Description:   "Recordatorio amable de renovación mensual",
			Category:      "Streaming",
			Content:       "🔔 *RECORDATORIO DE RENOVACIÓN*\n\nHola {{cursor}}, tu suscripción vence hoy ({{date:DD/MM/YYYY}}).\n\n✨ Si renuevas hoy mantienes tu mismo perfil e historial sin perder nada.\n¿Deseas renovar tu plan actual o aprovechar el *Combo 2x1* este mes?",
			TriggerMode:   expander.TriggerSeparator,
			CaseMode:      expander.CaseInsensitive,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		},
	}
}

func (a *App) reloadTrie() error {
	a.mu.RLock()
	cfg := a.settings
	a.mu.RUnlock()

	words, err := a.store.LoadActiveWords(cfg.LearnThreshold)
	if err != nil {
		return err
	}
	a.auto.Load(words, cfg.NormalizeAccents)
	return nil
}
