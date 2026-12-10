package autocomplete

import (
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// WordEntry represents a dictionary or learned word indexed by the Trie.
type WordEntry struct {
	ID         int64  `json:"id"`
	WordlistID int64  `json:"wordlistId"`
	Word       string `json:"word"`
	wordLower  string
	Frequency  int64  `json:"frequency"`
	Priority   int    `json:"priority"`
	Learned    bool   `json:"learned"`
}

// Suggestion represents a ranked Auto Complete candidate.
type Suggestion struct {
	Word      string `json:"word"`
	Display   string `json:"display"`
	Frequency int64  `json:"frequency"`
	Learned   bool   `json:"learned"`
}

type trieNode struct {
	children map[rune]*trieNode
	entries  []int // indices into Engine.entries
}

// Engine provides thread-safe, sub-millisecond prefix autocomplete over a Trie.
type Engine struct {
	mu      sync.RWMutex
	root    *trieNode
	entries []WordEntry
	byKey   map[string]int
}

// NewEngine initializes an empty Auto Complete Trie engine.
func NewEngine() *Engine {
	return &Engine{
		root:  &trieNode{children: make(map[rune]*trieNode)},
		byKey: make(map[string]int),
	}
}

// Load rebuilds the in-memory Trie from a batch of word entries.
func (e *Engine) Load(words []WordEntry, normalizeAccents bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.root = &trieNode{children: make(map[rune]*trieNode)}
	e.entries = make([]WordEntry, 0, len(words))
	e.byKey = make(map[string]int, len(words))

	for _, w := range words {
		e.insertLocked(w, normalizeAccents)
	}
}

// UpsertWord inserts or updates a single word's frequency/learned flag in-place.
func (e *Engine) UpsertWord(w WordEntry, normalizeAccents bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.insertLocked(w, normalizeAccents)
}

func (e *Engine) insertLocked(w WordEntry, normalizeAccents bool) {
	clean := strings.TrimSpace(w.Word)
	if clean == "" {
		return
	}
	exactKey := strings.ToLower(clean)
	if idx, exists := e.byKey[exactKey]; exists {
		if w.Learned {
			e.entries[idx].Learned = true
		}
		if w.Frequency > e.entries[idx].Frequency {
			e.entries[idx].Frequency = w.Frequency
		}
		return
	}

	idx := len(e.entries)
	w.Word = clean
	w.wordLower = exactKey
	e.entries = append(e.entries, w)
	e.byKey[exactKey] = idx

	folded := normalizeRunes(clean, normalizeAccents)
	node := e.root
	for _, r := range folded {
		next, ok := node.children[r]
		if !ok {
			next = &trieNode{children: make(map[rune]*trieNode)}
			node.children[r] = next
		}
		node = next
	}
	node.entries = append(node.entries, idx)
}

// Suggest returns up to max ranked completions matching prefix.
func (e *Engine) Suggest(prefix string, max int, normalizeAccents bool) []Suggestion {
	if max <= 0 || prefix == "" {
		return nil
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	folded := normalizeRunes(prefix, normalizeAccents)
	if len(folded) == 0 {
		return nil
	}

	node := e.root
	for _, r := range folded {
		next, ok := node.children[r]
		if !ok {
			return nil
		}
		node = next
	}

	var indices []int
	collect(node, &indices, 512)
	if len(indices) == 0 {
		return nil
	}

	prefixLower := strings.ToLower(prefix)
	sort.Slice(indices, func(i, j int) bool {
		a := e.entries[indices[i]]
		b := e.entries[indices[j]]
		sa := scoreEntry(a, prefixLower)
		sb := scoreEntry(b, prefixLower)
		if sa != sb {
			return sa > sb
		}
		if len(a.Word) != len(b.Word) {
			return len(a.Word) < len(b.Word)
		}
		return a.Word < b.Word
	})

	if len(indices) > max {
		indices = indices[:max]
	}

	out := make([]Suggestion, 0, len(indices))
	for _, idx := range indices {
		entry := e.entries[idx]
		// Skip exact same word if identical length & casing.
		if strings.EqualFold(entry.Word, prefix) && entry.Word == prefix {
			continue
		}
		out = append(out, Suggestion{
			Word:      entry.Word,
			Display:   adaptCase(entry.Word, prefix),
			Frequency: entry.Frequency,
			Learned:   entry.Learned,
		})
	}
	return out
}

func collect(n *trieNode, out *[]int, capLimit int) {
	if len(*out) >= capLimit {
		return
	}
	for _, idx := range n.entries {
		*out = append(*out, idx)
		if len(*out) >= capLimit {
			return
		}
	}
	for _, child := range n.children {
		collect(child, out, capLimit)
		if len(*out) >= capLimit {
			return
		}
	}
}

func scoreEntry(e WordEntry, prefixLower string) int64 {
	score := e.Frequency + int64(e.Priority)*100
	if e.Learned {
		score += e.Frequency*10 + 500
	}
	if strings.HasPrefix(e.wordLower, prefixLower) {
		score += 1000
	}
	return score
}

// ShouldLearn checks whether a completed token is safe and useful to learn
// (pure Unicode letters >= minLen, filtering out numbers/codes/passwords).
func ShouldLearn(word string, minLen int) bool {
	if utf8.RuneCountInString(word) < minLen {
		return false
	}
	for _, r := range word {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

func adaptCase(word, prefix string) string {
	pr := []rune(prefix)
	if len(pr) == 0 {
		return word
	}
	allUpper := len(pr) >= 2
	for _, r := range pr {
		if unicode.IsLetter(r) && !unicode.IsUpper(r) {
			allUpper = false
			break
		}
	}
	if allUpper {
		return strings.ToUpper(word)
	}
	if unicode.IsUpper(pr[0]) {
		wr := []rune(word)
		if len(wr) > 0 {
			wr[0] = unicode.ToUpper(wr[0])
			return string(wr)
		}
	}
	return word
}

func normalizeRunes(s string, foldAccents bool) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range strings.ToLower(s) {
		if foldAccents {
			r = foldSpanishAccent(r)
		}
		out = append(out, r)
	}
	return out
}

func foldSpanishAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	default:
		return r
	}
}
