package storage

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ExportZipBackup creates a portable .zip archive containing keyflow-backup.json
// and all referenced attachment files under media/.
func (s *Store) ExportZipBackup(dataDir string) ([]byte, error) {
	cfg, err := s.GetSettings()
	if err != nil {
		return nil, err
	}
	snippets, err := s.ListSnippets()
	if err != nil {
		return nil, err
	}
	learned, err := s.ListLearnedWords()
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	addedMedia := make(map[string]bool)

	for i := range snippets {
		att := strings.TrimSpace(snippets[i].AttachmentPath)
		if att == "" {
			continue
		}
		absPath := att
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join(dataDir, att)
		}
		info, err := os.Stat(absPath)
		if err != nil || info.IsDir() {
			continue
		}
		relZip := filepath.ToSlash(filepath.Join("media", filepath.Base(absPath)))
		snippets[i].AttachmentPath = relZip
		if addedMedia[relZip] {
			continue
		}
		if err := addFileToZip(zw, absPath, relZip); err != nil {
			_ = zw.Close()
			return nil, err
		}
		addedMedia[relZip] = true
	}

	bundle := BackupBundle{
		Version:      1,
		ExportedAt:   time.Now().UTC().Format(time.RFC3339),
		Settings:     cfg,
		Snippets:     snippets,
		LearnedWords: learned,
	}
	jsonBytes, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		_ = zw.Close()
		return nil, err
	}
	jw, err := zw.Create("keyflow-backup.json")
	if err != nil {
		_ = zw.Close()
		return nil, err
	}
	if _, err := jw.Write(jsonBytes); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ImportBackupAuto restores from either a portable .zip (with media/) or a plain .json backup.
func (s *Store) ImportBackupAuto(data []byte, dataDir string) (int, error) {
	if len(data) < 4 || data[0] != 'P' || data[1] != 'K' {
		return s.ImportJSON(data)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return 0, fmt.Errorf("read zip backup: %w", err)
	}

	mediaRoot := filepath.Join(dataDir, "media")
	if err := os.MkdirAll(mediaRoot, 0o755); err != nil {
		return 0, err
	}

	var jsonData []byte
	for _, f := range zr.File {
		cleanName := filepath.ToSlash(filepath.Clean(f.Name))
		if strings.HasPrefix(cleanName, "../") || cleanName == ".." || filepath.IsAbs(f.Name) {
			continue
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if cleanName == "keyflow-backup.json" {
			rc, err := f.Open()
			if err != nil {
				return 0, err
			}
			jsonData, err = io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return 0, err
			}
			continue
		}
		if strings.HasPrefix(cleanName, "media/") {
			target := filepath.Join(dataDir, filepath.FromSlash(cleanName))
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return 0, err
			}
			rc, err := f.Open()
			if err != nil {
				return 0, err
			}
			out, err := os.Create(target)
			if err != nil {
				_ = rc.Close()
				return 0, err
			}
			_, copyErr := io.Copy(out, rc)
			_ = out.Close()
			_ = rc.Close()
			if copyErr != nil {
				return 0, copyErr
			}
		}
	}

	if len(jsonData) == 0 {
		return 0, fmt.Errorf("zip backup missing keyflow-backup.json")
	}
	return s.ImportJSON(jsonData)
}

func addFileToZip(zw *zip.Writer, srcPath, zipPath string) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer f.Close()

	w, err := zw.Create(zipPath)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}
