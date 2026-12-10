package macro

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var macroPattern = regexp.MustCompile(`\{\{([a-zA-Z]+)(?::([^}]*))?\}\}`)

// EvalOptions supplies runtime context to macro expansion.
type EvalOptions struct {
	Now            time.Time
	Clipboard      func() string
	SelectedOption string
}

// EvalResult contains the resolved expansion text, optional cursor rewind count,
// and any pending multiple-choice options that require user selection.
type EvalResult struct {
	Text       string
	CursorBack int
	Options    []string
}

// Evaluate resolves dynamic macros in a snippet template.
func Evaluate(template string, opts EvalOptions) EvalResult {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}

	var options []string
	var b strings.Builder
	last := 0
	cursorMarkerPos := -1

	matches := macroPattern.FindAllStringSubmatchIndex(template, -1)
	for _, m := range matches {
		b.WriteString(template[last:m[0]])
		name := strings.ToLower(template[m[2]:m[3]])
		arg := ""
		if m[4] >= 0 && m[5] >= 0 {
			arg = template[m[4]:m[5]]
		}

		switch name {
		case "date":
			layout := "2006-01-02"
			if arg != "" {
				layout = translateDateTimeLayout(arg)
			}
			b.WriteString(now.Format(layout))
		case "time":
			layout := "15:04"
			if arg != "" {
				layout = translateDateTimeLayout(arg)
			}
			b.WriteString(now.Format(layout))
		case "clipboard":
			if opts.Clipboard != nil {
				b.WriteString(opts.Clipboard())
			}
		case "cursor":
			if cursorMarkerPos < 0 {
				cursorMarkerPos = b.Len()
			}
		case "select":
			parts := splitNonEmpty(arg, "|")
			if len(parts) > 0 {
				if opts.SelectedOption != "" {
					b.WriteString(opts.SelectedOption)
				} else if options == nil {
					options = parts
				}
			}
		default:
			b.WriteString(template[m[0]:m[1]])
		}
		last = m[1]
	}
	b.WriteString(template[last:])

	out := b.String()
	cursorBack := 0
	if cursorMarkerPos >= 0 && cursorMarkerPos <= len(out) {
		// Normalize CRLF to LF when counting editor cursor steps left.
		tail := strings.ReplaceAll(out[cursorMarkerPos:], "\r\n", "\n")
		cursorBack = utf8.RuneCountInString(tail)
	}

	return EvalResult{
		Text:       out,
		CursorBack: cursorBack,
		Options:    options,
	}
}

func splitNonEmpty(s, sep string) []string {
	raw := strings.Split(s, sep)
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func translateDateTimeLayout(layout string) string {
	replacer := strings.NewReplacer(
		"YYYY", "2006",
		"YY", "06",
		"MM", "01",
		"DD", "02",
		"HH", "15",
		"mm", "04",
		"ss", "05",
	)
	return replacer.Replace(layout)
}
