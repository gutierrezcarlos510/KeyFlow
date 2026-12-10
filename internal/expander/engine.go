package expander

import (
	"path/filepath"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/local/keyflow/internal/config"
)

const maxBufferRunes = 128

const (
	TriggerSeparator = "separator"
	TriggerImmediate = "immediate"

	CaseSmart       = "smart"
	CaseExact       = "exact"
	CaseInsensitive = "insensitive"

	FilterAll   = "all"
	FilterAllow = "allow"
	FilterDeny  = "deny"
)

// Snippet represents a single Text Expander rule.
type Snippet struct {
	ID            int64    `json:"id"`
	Trigger       string   `json:"trigger"`
	Description   string   `json:"description"`
	Category      string   `json:"category"`
	Content       string   `json:"content"`
	Options       []string `json:"options"`
	TriggerMode   string   `json:"triggerMode"`
	CaseMode      string   `json:"caseMode"`
	AppFilterMode string   `json:"appFilterMode"`
	AppFilterList []string `json:"appFilterList"`
	Enabled          bool     `json:"enabled"`
	UsageCount       int64    `json:"usageCount"`
	UpdatedAt        string   `json:"updatedAt"`
	AttachmentPath   string   `json:"attachmentPath"`
	AttachmentAnyApp bool     `json:"attachmentAnyApp"`
	AutoSendEnter    bool     `json:"autoSendEnter"`
}

// MatchResult describes a matched snippet and how the injector should replace it.
type MatchResult struct {
	Matched        bool
	Snippet        Snippet
	TypedTrigger   string
	BackspaceCount int
	Delimiter      rune
	SuppressKey    bool
}

// Engine tracks the rolling typing buffer and matches Text Expander rules.
type Engine struct {
	mu       sync.RWMutex
	snippets []Snippet
	settings config.Settings
	buffer   []rune
}

// NewEngine creates a Text Expander engine initialized with settings and snippets.
func NewEngine(settings config.Settings, snippets []Snippet) *Engine {
	e := &Engine{
		settings: settings,
		buffer:   make([]rune, 0, maxBufferRunes),
	}
	e.SetSnippets(snippets)
	return e
}

// SetSettings updates matching configuration.
func (e *Engine) SetSettings(s config.Settings) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.settings = s
}

// SetSnippets replaces the active snippet list.
func (e *Engine) SetSnippets(snippets []Snippet) {
	e.mu.Lock()
	defer e.mu.Unlock()
	copied := make([]Snippet, len(snippets))
	copy(copied, snippets)
	e.snippets = copied
}

// ResetBuffer clears the rolling input buffer (on focus change, click, navigation, etc.).
func (e *Engine) ResetBuffer() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.buffer = e.buffer[:0]
}

// Backspace removes the last rune from the rolling buffer.
func (e *Engine) Backspace() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.buffer) > 0 {
		e.buffer = e.buffer[:len(e.buffer)-1]
	}
}

// CurrentWord returns the trailing Unicode letter sequence in the rolling buffer
// (used by Auto Complete).
func (e *Engine) CurrentWord() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	start := len(e.buffer)
	for start > 0 && isWordRune(e.buffer[start-1]) {
		start--
	}
	return string(e.buffer[start:])
}

// QuickMenuQuery checks whether the trailing portion of the rolling buffer starts
// with prefix on a valid boundary (start of buffer or whitespace) without spaces/newlines.
func (e *Engine) QuickMenuQuery(prefix string) (query string, fullTyped string, active bool) {
	if prefix == "" {
		return "", "", false
	}
	e.mu.RLock()
	defer e.mu.RUnlock()

	bufStr := string(e.buffer)
	idx := strings.LastIndex(bufStr, prefix)
	if idx < 0 {
		return "", "", false
	}
	if idx > 0 {
		prev, _ := utf8.DecodeLastRuneInString(bufStr[:idx])
		if prev != ' ' && prev != '\t' && prev != '\n' && prev != '\r' {
			return "", "", false
		}
	}
	after := bufStr[idx+len(prefix):]
	if strings.ContainsAny(after, " \t\r\n") {
		return "", "", false
	}
	return after, bufStr[idx:], true
}

// Categories returns "Todas" followed by unique sorted categories of enabled snippets.
func (e *Engine) Categories(activeApp string) []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	seen := make(map[string]bool)
	var cats []string
	for _, s := range e.snippets {
		if !s.Enabled || s.Trigger == "" {
			continue
		}
		if !appAllowed(s.AppFilterMode, s.AppFilterList, activeApp) {
			continue
		}
		c := strings.TrimSpace(s.Category)
		if c == "" {
			c = "General"
		}
		low := strings.ToLower(c)
		if !seen[low] {
			seen[low] = true
			cats = append(cats, c)
		}
	}
	for i := 1; i < len(cats); i++ {
		for j := i; j > 0 && strings.ToLower(cats[j]) < strings.ToLower(cats[j-1]); j-- {
			cats[j], cats[j-1] = cats[j-1], cats[j]
		}
	}
	return append([]string{"Todas"}, cats...)
}

// SearchSnippets returns enabled snippets allowed for activeApp matching query and optional category,
// ranked by trigger prefix match, trigger substring, description substring, and usage.
func (e *Engine) SearchSnippets(query, category, activeApp string, limit int) []Snippet {
	if limit <= 0 {
		limit = 9
	}
	e.mu.RLock()
	defer e.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	catFilter := strings.TrimSpace(category)
	filterByCat := catFilter != "" && !strings.EqualFold(catFilter, "Todas")

	type scored struct {
		sn    Snippet
		score int
	}
	var matches []scored
	for _, s := range e.snippets {
		if !s.Enabled || s.Trigger == "" {
			continue
		}
		if !appAllowed(s.AppFilterMode, s.AppFilterList, activeApp) {
			continue
		}
		if filterByCat {
			sc := strings.TrimSpace(s.Category)
			if sc == "" {
				sc = "General"
			}
			if !strings.EqualFold(sc, catFilter) {
				continue
			}
		}
		sc := 0
		if q != "" {
			trigLow := strings.ToLower(s.Trigger)
			descLow := strings.ToLower(s.Description)
			switch {
			case trigLow == q:
				sc = 400
			case strings.HasPrefix(trigLow, q):
				sc = 300
			case strings.Contains(trigLow, q):
				sc = 200
			case strings.Contains(descLow, q):
				sc = 100
			default:
				continue
			}
		}
		matches = append(matches, scored{sn: s, score: sc})
	}

	// Insertion/bubble sort is tiny and avoids extra imports; slice is small.
	for i := 1; i < len(matches); i++ {
		for j := i; j > 0; j-- {
			a, b := matches[j-1], matches[j]
			swap := false
			if b.score != a.score {
				swap = b.score > a.score
			} else if b.sn.UsageCount != a.sn.UsageCount {
				swap = b.sn.UsageCount > a.sn.UsageCount
			} else {
				swap = strings.ToLower(b.sn.Trigger) < strings.ToLower(a.sn.Trigger)
			}
			if !swap {
				break
			}
			matches[j-1], matches[j] = matches[j], matches[j-1]
		}
	}

	if len(matches) > limit {
		matches = matches[:limit]
	}
	out := make([]Snippet, len(matches))
	for i, m := range matches {
		out[i] = m.sn
	}
	return out
}

// ProcessRune appends a typed character and checks for separator or immediate matches.
// activeApp is the process executable name (e.g. "notepad.exe").
func (e *Engine) ProcessRune(r rune, activeApp string) MatchResult {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.settings.ExpanderEnabled {
		e.appendRuneLocked(r)
		return MatchResult{}
	}

	if e.isDelimiterLocked(r) {
		if res := e.matchLocked(TriggerSeparator, r, activeApp); res.Matched {
			e.buffer = e.buffer[:0]
			return res
		}
		e.appendRuneLocked(r)
		return MatchResult{}
	}

	e.appendRuneLocked(r)
	if res := e.matchLocked(TriggerImmediate, 0, activeApp); res.Matched {
		e.buffer = e.buffer[:0]
		return res
	}
	return MatchResult{}
}

// ProcessSpecialKey handles non-character separator keys such as Space, Tab, or Enter.
func (e *Engine) ProcessSpecialKey(key rune, activeApp string) MatchResult {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.settings.ExpanderEnabled {
		e.appendSpecialLocked(key)
		return MatchResult{}
	}

	enabled := false
	switch key {
	case ' ':
		enabled = e.settings.TriggerOnSpace
	case '\t':
		enabled = e.settings.TriggerOnTab
	case '\n', '\r':
		enabled = e.settings.TriggerOnEnter
	}

	if enabled {
		if res := e.matchLocked(TriggerSeparator, key, activeApp); res.Matched {
			e.buffer = e.buffer[:0]
			return res
		}
	}

	e.appendSpecialLocked(key)
	return MatchResult{}
}

func (e *Engine) appendSpecialLocked(key rune) {
	if key == '\n' || key == '\r' {
		e.buffer = e.buffer[:0]
		return
	}
	e.appendRuneLocked(key)
}

func (e *Engine) appendRuneLocked(r rune) {
	if len(e.buffer) >= maxBufferRunes {
		copy(e.buffer, e.buffer[1:])
		e.buffer[len(e.buffer)-1] = r
		return
	}
	e.buffer = append(e.buffer, r)
}

func (e *Engine) isDelimiterLocked(r rune) bool {
	if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
		return true
	}
	return strings.ContainsRune(e.settings.Delimiters, r)
}

func (e *Engine) matchLocked(mode string, delim rune, activeApp string) MatchResult {
	bufStr := string(e.buffer)
	if bufStr == "" {
		return MatchResult{}
	}

	bufRunes := e.buffer
	var best Snippet
	var bestTyped string
	bestLen := -1

	for _, s := range e.snippets {
		if !s.Enabled || s.Trigger == "" {
			continue
		}
		sMode := s.TriggerMode
		if sMode == "" {
			sMode = TriggerSeparator
		}
		if sMode != mode {
			continue
		}
		if !appAllowed(s.AppFilterMode, s.AppFilterList, activeApp) {
			continue
		}

		trigRunes := []rune(s.Trigger)
		if len(trigRunes) > len(bufRunes) {
			continue
		}

		// Require word boundary before trigger when trigger starts with a word rune.
		startIdx := len(bufRunes) - len(trigRunes)
		if startIdx > 0 && isWordRune(trigRunes[0]) && isWordRune(bufRunes[startIdx-1]) {
			continue
		}

		tail := string(bufRunes[startIdx:])
		if !matchesTrigger(tail, s.Trigger, s.CaseMode) {
			continue
		}

		if len(trigRunes) > bestLen {
			bestLen = len(trigRunes)
			best = s
			bestTyped = tail
		}
	}

	if bestLen < 0 {
		return MatchResult{}
	}

	return MatchResult{
		Matched:        true,
		Snippet:        best,
		TypedTrigger:   bestTyped,
		BackspaceCount: utf8.RuneCountInString(bestTyped),
		Delimiter:      delim,
		SuppressKey:    mode == TriggerSeparator,
	}
}

func matchesTrigger(typed, trigger, caseMode string) bool {
	switch caseMode {
	case CaseExact:
		return typed == trigger
	default:
		return strings.EqualFold(typed, trigger)
	}
}

func appAllowed(mode string, list []string, activeApp string) bool {
	if mode == "" || mode == FilterAll || len(list) == 0 {
		return true
	}
	proc := strings.ToLower(filepath.Base(strings.TrimSpace(activeApp)))
	if proc == "" {
		return mode != FilterAllow
	}
	inList := false
	for _, item := range list {
		if strings.ToLower(filepath.Base(strings.TrimSpace(item))) == proc {
			inList = true
			break
		}
	}
	switch mode {
	case FilterAllow:
		return inList
	case FilterDeny:
		return !inList
	default:
		return true
	}
}

// ApplyCase adapts expansion capitalization to match how the user typed the trigger.
func ApplyCase(expansion, typedTrigger, caseMode string) string {
	if caseMode != CaseSmart || expansion == "" || typedTrigger == "" {
		return expansion
	}
	runes := []rune(typedTrigger)
	allUpper := true
	hasLetter := false
	firstUpper := false

	for i, r := range runes {
		if unicode.IsLetter(r) {
			hasLetter = true
			if i == 0 && unicode.IsUpper(r) {
				firstUpper = true
			}
			if !unicode.IsUpper(r) {
				allUpper = false
			}
		}
	}
	if !hasLetter {
		return expansion
	}
	if allUpper && len(runes) >= 2 {
		return strings.ToUpper(expansion)
	}
	if firstUpper {
		expRunes := []rune(expansion)
		expRunes[0] = unicode.ToUpper(expRunes[0])
		return string(expRunes)
	}
	return expansion
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
