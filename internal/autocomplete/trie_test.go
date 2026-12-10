package autocomplete

import (
	"fmt"
	"testing"
	"time"
)

func TestSuggestRankingAndSpanishAccents(t *testing.T) {
	eng := NewEngine()
	eng.Load([]WordEntry{
		{Word: "específico", Frequency: 50},
		{Word: "especial", Frequency: 20},
		{Word: "español", Frequency: 100, Learned: true},
	}, true)

	got := eng.Suggest("Esp", 5, true)
	if len(got) != 3 {
		t.Fatalf("got %d suggestions, want 3", len(got))
	}
	if got[0].Display != "Español" {
		t.Fatalf("expected learned top suggestion 'Español', got %q", got[0].Display)
	}
}

func TestShouldLearnFiltersPasswords(t *testing.T) {
	if !ShouldLearn("arquitectura", 5) {
		t.Fatalf("expected 'arquitectura' to be learnable")
	}
	if ShouldLearn("P@ssw0rd123", 5) {
		t.Fatalf("expected password-like string to be rejected")
	}
	if ShouldLearn("abc", 5) {
		t.Fatalf("expected short word to be rejected")
	}
}

func BenchmarkTrieSuggest50k(b *testing.B) {
	eng := NewEngine()
	words := make([]WordEntry, 50000)
	for i := range words {
		words[i] = WordEntry{
			Word:      fmt.Sprintf("palabra%05d", i),
			Frequency: int64(50000 - i),
		}
	}
	eng.Load(words, true)
	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		_ = eng.Suggest("palab", 8, true)
	}
	_ = start
}
