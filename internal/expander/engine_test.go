package expander

import (
	"testing"

	"github.com/local/keyflow/internal/config"
)

func TestSeparatorAndSmartCase(t *testing.T) {
	settings := config.DefaultSettings()
	snippets := []Snippet{
		{
			ID:          1,
			Trigger:     "btw",
			Content:     "by the way",
			TriggerMode: TriggerSeparator,
			CaseMode:    CaseSmart,
			Enabled:     true,
		},
	}
	eng := NewEngine(settings, snippets)

	for _, r := range "Btw" {
		if res := eng.ProcessRune(r, "notepad.exe"); res.Matched {
			t.Fatalf("should not match before delimiter")
		}
	}
	res := eng.ProcessSpecialKey(' ', "notepad.exe")
	if !res.Matched {
		t.Fatalf("expected separator match on space")
	}
	if res.BackspaceCount != 3 {
		t.Fatalf("got BackspaceCount=%d, want 3", res.BackspaceCount)
	}
	if got := ApplyCase(res.Snippet.Content, res.TypedTrigger, res.Snippet.CaseMode); got != "By the way" {
		t.Fatalf("got smart-cased %q, want %q", got, "By the way")
	}
}

func TestImmediateAndWordBoundary(t *testing.T) {
	settings := config.DefaultSettings()
	snippets := []Snippet{
		{
			ID:          1,
			Trigger:     "sig",
			Content:     "Atentamente,\nCarlos",
			TriggerMode: TriggerImmediate,
			CaseMode:    CaseInsensitive,
			Enabled:     true,
		},
	}
	eng := NewEngine(settings, snippets)

	// "asig" should NOT match because of word boundary check.
	for _, r := range "asig" {
		if res := eng.ProcessRune(r, "code.exe"); res.Matched {
			t.Fatalf("unexpected match inside word 'asig'")
		}
	}
	eng.ResetBuffer()

	eng.ProcessRune('s', "code.exe")
	eng.ProcessRune('i', "code.exe")
	res := eng.ProcessRune('g', "code.exe")
	if !res.Matched {
		t.Fatalf("expected immediate match for standalone 'sig'")
	}
}

func TestAppFilterDenyAndAllow(t *testing.T) {
	settings := config.DefaultSettings()
	snippets := []Snippet{
		{
			ID:            1,
			Trigger:       "cmd1",
			Content:       "echo ok",
			TriggerMode:   TriggerImmediate,
			AppFilterMode: FilterDeny,
			AppFilterList: []string{"WindowsTerminal.exe"},
			Enabled:       true,
		},
	}
	eng := NewEngine(settings, snippets)
	for _, r := range "cmd1" {
		if res := eng.ProcessRune(r, "windowsterminal.exe"); res.Matched {
			t.Fatalf("expected denied app not to match")
		}
	}
	eng.ResetBuffer()
	var matched bool
	for _, r := range "cmd1" {
		matched = eng.ProcessRune(r, "notepad.exe").Matched
	}
	if !matched {
		t.Fatalf("expected non-denied app to match")
	}
}

func TestQuickMenuQueryAndSearch(t *testing.T) {
	settings := config.DefaultSettings()
	snippets := []Snippet{
		{ID: 1, Trigger: "promo", Category: "Ventas", Description: "Promoción mensual", UsageCount: 5, Enabled: true},
		{ID: 2, Trigger: "precio", Category: "Ventas", Description: "Lista de precios", UsageCount: 10, Enabled: true},
		{ID: 3, Trigger: "saludo", Category: "Soporte", Description: "Saludo cordial", UsageCount: 1, Enabled: true},
		{ID: 4, Trigger: "oculto", Category: "Soporte", AppFilterMode: FilterDeny, AppFilterList: []string{"whatsapp.exe"}, Enabled: true},
	}
	eng := NewEngine(settings, snippets)

	// False positive "foo..bar" should not trigger quick menu.
	for _, r := range "foo..bar" {
		eng.ProcessRune(r, "whatsapp.exe")
	}
	if _, _, ok := eng.QuickMenuQuery(".."); ok {
		t.Fatalf("expected 'foo..bar' not to activate quick menu")
	}

	eng.ResetBuffer()
	for _, r := range "hola ..pr" {
		eng.ProcessRune(r, "whatsapp.exe")
	}
	q, full, ok := eng.QuickMenuQuery("..")
	if !ok || q != "pr" || full != "..pr" {
		t.Fatalf("got query=%q full=%q ok=%v", q, full, ok)
	}

	res := eng.SearchSnippets(q, "Todas", "whatsapp.exe", 9)
	if len(res) != 2 || res[0].Trigger != "precio" {
		t.Fatalf("expected 'precio' first (higher usage), got %+v", res)
	}

	soporte := eng.SearchSnippets("", "Soporte", "whatsapp.exe", 9)
	if len(soporte) != 1 || soporte[0].Trigger != "saludo" {
		t.Fatalf("expected only 'saludo' in Soporte, got %+v", soporte)
	}
	cats := eng.Categories("whatsapp.exe")
	if len(cats) != 3 || cats[0] != "Todas" {
		t.Fatalf("unexpected categories: %v", cats)
	}
}
