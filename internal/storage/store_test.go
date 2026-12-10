package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/local/keyflow/internal/expander"
)

func TestStoreCRUDExportImportAndFKP(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer st.Close()

	snippets, err := st.ListSnippets()
	if err != nil || len(snippets) == 0 {
		t.Fatalf("expected seeded starter snippets, got len=%d err=%v", len(snippets), err)
	}

	created, err := st.SaveSnippet(expander.Snippet{
		Trigger:          "addr",
		Description:      "Mi dirección",
		Category:         "Personal",
		Content:          "Av. Principal 123",
		TriggerMode:      expander.TriggerSeparator,
		CaseMode:         expander.CaseSmart,
		Enabled:          true,
		AttachmentPath:   "media/promo.png",
		AttachmentAnyApp: true,
		AutoSendEnter:    true,
	})
	if err != nil || created.ID == 0 {
		t.Fatalf("SaveSnippet failed: %v", err)
	}
	if created.AttachmentPath != "media/promo.png" || !created.AttachmentAnyApp || !created.AutoSendEnter {
		t.Fatalf("unexpected attachment fields: %+v", created)
	}

	freq, err := st.RecordLearnedWord("arquitectura")
	if err != nil || freq != 1 {
		t.Fatalf("RecordLearnedWord failed: freq=%d err=%v", freq, err)
	}

	fkpPath := filepath.Join(dir, "sample.fkp")
	if err := os.WriteFile(fkpPath, []byte("::div::<div></div>{Left 6}\n:*:jsn::{\"ok\":true}`n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	count, err := st.ImportFKPFile(fkpPath, "Web")
	if err != nil || count != 2 {
		t.Fatalf("ImportFKPFile got count=%d err=%v", count, err)
	}

	all, err := st.ListSnippets()
	if err != nil {
		t.Fatal(err)
	}
	var foundDiv bool
	for _, sn := range all {
		if sn.Trigger == "div" && sn.Content == "<div>{{cursor}}</div>" {
			foundDiv = true
		}
	}
	if !foundDiv {
		t.Fatalf("expected converted div snippet with {{cursor}}, got %+v", all)
	}

	backup, err := st.ExportJSON()
	if err != nil {
		t.Fatal(err)
	}

	dbPath2 := filepath.Join(dir, "restore.db")
	st2, err := Open(dbPath2)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()

	restored, err := st2.ImportJSON(backup)
	if err != nil || restored == 0 {
		t.Fatalf("ImportJSON failed: restored=%d err=%v", restored, err)
	}

	// Verify ZIP backup with physical media/ attachment roundtrip
	mediaFile := filepath.Join(dir, "media", "promo.png")
	if err := os.MkdirAll(filepath.Dir(mediaFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mediaFile, []byte{0x89, 0x50, 0x4E, 0x47}, 0o644); err != nil {
		t.Fatal(err)
	}
	zipBytes, err := st.ExportZipBackup(dir)
	if err != nil {
		t.Fatalf("ExportZipBackup failed: %v", err)
	}

	dir3 := t.TempDir()
	st3, err := Open(filepath.Join(dir3, "restored-zip.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st3.Close()

	zipRestored, err := st3.ImportBackupAuto(zipBytes, dir3)
	if err != nil || zipRestored == 0 {
		t.Fatalf("ImportBackupAuto failed: restored=%d err=%v", zipRestored, err)
	}
	if _, err := os.Stat(filepath.Join(dir3, "media", "promo.png")); err != nil {
		t.Fatalf("expected restored media/promo.png in target dataDir: %v", err)
	}
}
