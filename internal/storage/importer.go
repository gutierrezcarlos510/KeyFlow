package storage

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/local/keyflow/internal/expander"
)

var fkpLeftRe = regexp.MustCompile(`\{Left\s+(\d+)\}`)

// ImportWordlistFile reads a plain-text dictionary (.txt, one word per line)
// and registers it as an enabled Auto Complete wordlist.
func (s *Store) ImportWordlistFile(path, name, language string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	if name == "" {
		base := filepath.Base(path)
		name = strings.TrimSuffix(base, filepath.Ext(base))
	}
	if language == "" {
		language = "custom"
	}

	var words []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		// Support optional tab/comma-separated frequency column: "word\tfreq".
		if fields := strings.Fields(line); len(fields) > 0 {
			words = append(words, fields[0])
		}
	}
	if err := sc.Err(); err != nil {
		return 0, err
	}
	if _, err := s.CreateWordlistWithWords(name, language, 3, words); err != nil {
		return 0, err
	}
	return len(words), nil
}

// ImportFKPFile performs read-only migration of user phrase lines (`:flags:trigger::expansion`)
// into clean-room KeyFlow snippets.
func (s *Store) ImportFKPFile(path, category string) (int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if category == "" {
		base := filepath.Base(path)
		category = strings.TrimSuffix(base, filepath.Ext(base))
	}

	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	count := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, ":") {
			continue
		}
		rest := line[1:]
		flagEnd := strings.Index(rest, ":")
		if flagEnd < 0 {
			continue
		}
		flags := rest[:flagEnd]
		afterFlags := rest[flagEnd+1:]
		sepIdx := strings.Index(afterFlags, "::")
		if sepIdx <= 0 {
			continue
		}
		trigger := afterFlags[:sepIdx]
		expansion := afterFlags[sepIdx+2:]
		if trigger == "" || expansion == "" {
			continue
		}

		mode := expander.TriggerSeparator
		if strings.Contains(flags, "*") {
			mode = expander.TriggerImmediate
		}
		caseMode := expander.CaseSmart
		if strings.Contains(flags, "C") {
			caseMode = expander.CaseExact
		}

		converted := convertFKPExpansion(expansion)
		_, err := s.SaveSnippet(expander.Snippet{
			Trigger:       trigger,
			Category:      category,
			Content:       converted,
			TriggerMode:   mode,
			CaseMode:      caseMode,
			AppFilterMode: expander.FilterAll,
			Enabled:       true,
		})
		if err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func convertFKPExpansion(raw string) string {
	s := strings.ReplaceAll(raw, "`n", "\n")
	s = strings.ReplaceAll(s, "`t", "\t")
	s = strings.ReplaceAll(s, "{!}", "!")

	// Convert {Left N} at or near the end into {{cursor}} at the target rune offset.
	if loc := fkpLeftRe.FindStringSubmatchIndex(s); loc != nil {
		n, err := strconv.Atoi(s[loc[2]:loc[3]])
		if err == nil && n > 0 {
			withoutTag := s[:loc[0]] + s[loc[1]:]
			runes := []rune(withoutTag)
			insertAt := len(runes) - n
			if insertAt < 0 {
				insertAt = 0
			}
			return string(runes[:insertAt]) + "{{cursor}}" + string(runes[insertAt:])
		}
	}
	return s
}
