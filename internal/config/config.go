package config

import (
	"os"
	"path/filepath"
)

const AppName = "KeyFlow"

// Settings holds all user-configurable runtime options for KeyFlow.
type Settings struct {
	ExpanderEnabled     bool   `json:"expanderEnabled"`
	Delimiters          string `json:"delimiters"`
	TriggerOnSpace      bool   `json:"triggerOnSpace"`
	TriggerOnTab        bool   `json:"triggerOnTab"`
	TriggerOnEnter      bool   `json:"triggerOnEnter"`
	KeepDelimiter       bool   `json:"keepDelimiter"`
	ClipboardThreshold  int    `json:"clipboardThreshold"`
	KeyDelayMs          int    `json:"keyDelayMs"`
	PasteDelayMs        int    `json:"pasteDelayMs"`
	AutoCompleteEnabled bool   `json:"autoCompleteEnabled"`
	MinPrefixLength     int    `json:"minPrefixLength"`
	MaxSuggestions      int    `json:"maxSuggestions"`
	AcceptTab           bool   `json:"acceptTab"`
	AcceptEnter         bool   `json:"acceptEnter"`
	AcceptNumbers       bool   `json:"acceptNumbers"`
	AppendSpaceOnAccept bool   `json:"appendSpaceOnAccept"`
	NormalizeAccents    bool   `json:"normalizeAccents"`
	LearnEnabled        bool   `json:"learnEnabled"`
	LearnMinLength      int    `json:"learnMinLength"`
	LearnThreshold      int    `json:"learnThreshold"`
	PauseHotkey         string `json:"pauseHotkey"`
	Theme               string `json:"theme"`
	StartWithWindows         bool   `json:"startWithWindows"`
	QuickMenuEnabled         bool   `json:"quickMenuEnabled"`
	QuickMenuPrefix          string `json:"quickMenuPrefix"`
	QuickMenuCategoryFilter  bool   `json:"quickMenuCategoryFilter"`
	AttachmentCaptionDelayMs int    `json:"attachmentCaptionDelayMs"`
}

// DefaultSettings returns clean-room defaults tuned for Windows desktop editing.
func DefaultSettings() Settings {
	return Settings{
		ExpanderEnabled:     true,
		Delimiters:          `-()[]{}:;'"/\,.?!`,
		TriggerOnSpace:      true,
		TriggerOnTab:        true,
		TriggerOnEnter:      true,
		KeepDelimiter:       true,
		ClipboardThreshold:  24,
		KeyDelayMs:          0,
		PasteDelayMs:        120,
		AutoCompleteEnabled: true,
		MinPrefixLength:     3,
		MaxSuggestions:      8,
		AcceptTab:           true,
		AcceptEnter:         true,
		AcceptNumbers:       true,
		AppendSpaceOnAccept: false,
		NormalizeAccents:    true,
		LearnEnabled:        true,
		LearnMinLength:      5,
		LearnThreshold:      3,
		PauseHotkey:         "Ctrl+Alt+P",
		Theme:               "dark",
		StartWithWindows:         false,
		QuickMenuEnabled:         true,
		QuickMenuPrefix:          "..",
		QuickMenuCategoryFilter:  true,
		AttachmentCaptionDelayMs: 600,
	}
}

// ResolveDataDir determines where SQLite and logs live based on portable mode.
func ResolveDataDir(portable bool) (string, error) {
	var base string
	if portable {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		base = filepath.Dir(exe)
	} else {
		cfgDir, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(cfgDir, AppName)
	}
	if err := os.MkdirAll(filepath.Join(base, "media"), 0o755); err != nil {
		return "", err
	}
	return base, nil
}
