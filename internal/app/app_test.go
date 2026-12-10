//go:build windows

package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/local/keyflow/internal/config"
	"github.com/local/keyflow/internal/expander"
	"github.com/local/keyflow/internal/storage"
)

func TestInstallStreamingPackIdempotentAndPreview(t *testing.T) {
	dir := t.TempDir()
	st, err := storage.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	cfg, _ := st.GetSettings()
	a := &App{
		dataDir:  dir,
		store:    st,
		expander: expander.NewEngine(cfg, nil),
		settings: cfg,
	}

	first, err := a.InstallStreamingPack()
	if err != nil {
		t.Fatalf("first InstallStreamingPack failed: %v", err)
	}
	if first != 8 {
		t.Fatalf("expected 8 inserted snippets, got %d", first)
	}

	second, err := a.InstallStreamingPack()
	if err != nil {
		t.Fatalf("second InstallStreamingPack failed: %v", err)
	}
	if second != 0 {
		t.Fatalf("expected 0 duplicates on second install, got %d", second)
	}

	// Verify GetAttachmentPreview encodes a PNG inside media/
	mediaDir := filepath.Join(dir, "media")
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	imgPath := filepath.Join(mediaDir, "promo.png")
	if err := os.WriteFile(imgPath, []byte{0x89, 0x50, 0x4E, 0x47}, 0o644); err != nil {
		t.Fatal(err)
	}
	uri, err := a.GetAttachmentPreview("media/promo.png")
	if err != nil || uri == "" {
		t.Fatalf("expected data URI preview, got %q err=%v", uri, err)
	}
	if config.DefaultSettings().QuickMenuPrefix != ".." {
		t.Fatalf("expected default quick menu prefix '..'")
	}
}
