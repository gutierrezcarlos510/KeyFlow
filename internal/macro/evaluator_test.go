package macro

import (
	"testing"
	"time"
)

func TestEvaluateDateTimeClipboardCursor(t *testing.T) {
	fixed := time.Date(2026, 12, 10, 14, 5, 9, 0, time.UTC)
	res := Evaluate("Hola {{clipboard}} ({{date:DD/MM/YYYY}} {{time}}) -> {{cursor}}!", EvalOptions{
		Now:       fixed,
		Clipboard: func() string { return "Carlos" },
	})
	want := "Hola Carlos (10/12/2026 14:05) -> !"
	if res.Text != want {
		t.Fatalf("got %q, want %q", res.Text, want)
	}
	if res.CursorBack != 1 {
		t.Fatalf("got CursorBack=%d, want 1", res.CursorBack)
	}
	if len(res.Options) != 0 {
		t.Fatalf("expected no select options, got %v", res.Options)
	}
}

func TestEvaluateSelectPendingAndResolved(t *testing.T) {
	pending := Evaluate("Saludos, {{select:Atentamente|Cordialmente|Un abrazo}}", EvalOptions{})
	if len(pending.Options) != 3 {
		t.Fatalf("expected 3 options, got %v", pending.Options)
	}

	resolved := Evaluate("Saludos, {{select:Atentamente|Cordialmente|Un abrazo}}", EvalOptions{
		SelectedOption: "Cordialmente",
	})
	if resolved.Text != "Saludos, Cordialmente" {
		t.Fatalf("got %q", resolved.Text)
	}
	if len(resolved.Options) != 0 {
		t.Fatalf("expected options cleared when SelectedOption is provided")
	}
}
