package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/local/keyflow/internal/autocomplete"
	"github.com/local/keyflow/internal/config"
	"github.com/local/keyflow/internal/expander"
)

// Wordlist represents a dictionary source for Auto Complete.
type Wordlist struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Language  string `json:"language"`
	Enabled   bool   `json:"enabled"`
	Priority  int    `json:"priority"`
	WordCount int    `json:"wordCount"`
}

// LearnedWord represents a user word captured by the Auto Complete learner.
type LearnedWord struct {
	Word       string `json:"word"`
	Frequency  int64  `json:"frequency"`
	LastUsedAt string `json:"lastUsedAt"`
}

// BackupBundle is the portable JSON export/import schema.
type BackupBundle struct {
	Version      int                `json:"version"`
	ExportedAt   string             `json:"exportedAt"`
	Settings     config.Settings    `json:"settings"`
	Snippets     []expander.Snippet `json:"snippets"`
	LearnedWords []LearnedWord      `json:"learnedWords"`
}

// Store persists snippets, wordlists, learned words, and settings in SQLite.
type Store struct {
	db *sql.DB
}

// Open initializes or opens the SQLite database and runs schema migrations.
func Open(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("apply pragma %q: %w", p, err)
		}
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.seedDefaults(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying SQLite connection.
func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS snippets (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	trigger TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT 'General',
	content TEXT NOT NULL,
	options_json TEXT NOT NULL DEFAULT '[]',
	trigger_mode TEXT NOT NULL DEFAULT 'separator',
	case_mode TEXT NOT NULL DEFAULT 'smart',
	app_filter_mode TEXT NOT NULL DEFAULT 'all',
	app_filter_list_json TEXT NOT NULL DEFAULT '[]',
	enabled INTEGER NOT NULL DEFAULT 1,
	usage_count INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_snippets_trigger ON snippets(trigger);

CREATE TABLE IF NOT EXISTS wordlists (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	language TEXT NOT NULL DEFAULT 'es',
	enabled INTEGER NOT NULL DEFAULT 1,
	priority INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS words (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	wordlist_id INTEGER NOT NULL REFERENCES wordlists(id) ON DELETE CASCADE,
	word TEXT NOT NULL,
	word_lower TEXT NOT NULL,
	base_frequency INTEGER NOT NULL DEFAULT 1,
	UNIQUE(wordlist_id, word_lower)
);

CREATE INDEX IF NOT EXISTS idx_words_wordlist ON words(wordlist_id);

CREATE TABLE IF NOT EXISTS learned_words (
	word_lower TEXT PRIMARY KEY,
	word TEXT NOT NULL,
	frequency INTEGER NOT NULL DEFAULT 1,
	last_used_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	// Idempotent column additions for existing databases.
	alters := []string{
		`ALTER TABLE snippets ADD COLUMN attachment_path TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE snippets ADD COLUMN attachment_any_app INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE snippets ADD COLUMN auto_send_enter INTEGER NOT NULL DEFAULT 0`,
	}
	for _, stmt := range alters {
		_, _ = s.db.Exec(stmt)
	}
	return nil
}

func (s *Store) seedDefaults() error {
	var snippetCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM snippets`).Scan(&snippetCount); err != nil {
		return err
	}
	if snippetCount == 0 {
		starter := []expander.Snippet{
			{
				Trigger:       "saludo",
				Description:   "Saludo con selección de tono",
				Category:      "Correo",
				Content:       "{{select:Hola,|Buenos días,|Estimado/a,}}\n\n{{cursor}}\n\nSaludos cordiales.",
				TriggerMode:   expander.TriggerSeparator,
				CaseMode:      expander.CaseSmart,
				AppFilterMode: expander.FilterAll,
				Enabled:       true,
			},
			{
				Trigger:       "hoy",
				Description:   "Fecha actual DD/MM/YYYY",
				Category:      "Fechas",
				Content:       "{{date:DD/MM/YYYY}}",
				TriggerMode:   expander.TriggerSeparator,
				CaseMode:      expander.CaseInsensitive,
				AppFilterMode: expander.FilterAll,
				Enabled:       true,
			},
			{
				Trigger:       "hora",
				Description:   "Hora actual HH:mm",
				Category:      "Fechas",
				Content:       "{{time:HH:mm}}",
				TriggerMode:   expander.TriggerSeparator,
				CaseMode:      expander.CaseInsensitive,
				AppFilterMode: expander.FilterAll,
				Enabled:       true,
			},
		}
		for _, sn := range starter {
			if _, err := s.SaveSnippet(sn); err != nil {
				return err
			}
		}
	}

	var wlCount int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM wordlists`).Scan(&wlCount); err != nil {
		return err
	}
	if wlCount == 0 {
		esWords := []string{
			"administración", "agradecimiento", "aplicación", "aprobación", "arquitectura",
			"atentamente", "autenticación", "automatización", "biblioteca", "calendario",
			"características", "certificado", "colaboración", "comunicación", "configuración",
			"confirmación", "conocimiento", "construcción", "coordinación", "cordialmente",
			"correspondiente", "departamento", "desarrollo", "descripción", "diagnóstico",
			"diccionario", "documentación", "eficiencia", "eliminación", "entendimiento",
			"especificación", "estadísticas", "estructura", "evaluación", "experiencia",
			"exportación", "funcionalidad", "herramienta", "implementación", "importación",
			"información", "infraestructura", "inicialización", "instalación", "integración",
			"interfaz", "investigación", "mantenimiento", "optimización", "organización",
			"parámetros", "planificación", "portapapeles", "presentación", "prioridad",
			"procedimiento", "procesamiento", "programación", "propuesta", "recomendación",
			"rendimiento", "repositorio", "requerimiento", "resolución", "responsabilidad",
			"seguimiento", "seguridad", "selección", "sincronización", "solución",
			"sugerencia", "tecnología", "verificación",
		}
		enWords := []string{
			"acknowledgment", "administration", "application", "architecture", "authentication",
			"automation", "availability", "background", "benchmark", "configuration",
			"confirmation", "connection", "consideration", "consistent", "contribution",
			"coordination", "customization", "database", "deployment", "description",
			"development", "diagnostics", "dictionary", "documentation", "efficiency",
			"environment", "evaluation", "exception", "experience", "explanation",
			"framework", "functionality", "implementation", "improvement", "information",
			"infrastructure", "initialization", "integration", "interface", "investigation",
			"maintenance", "management", "notification", "optimization", "organization",
			"parameters", "performance", "persistence", "presentation", "productivity",
			"programming", "recommendation", "repository", "requirement", "resolution",
			"responsibility", "scheduling", "security", "selection", "specification",
			"suggestion", "synchronization", "technology", "verification", "workflow",
		}
		if _, err := s.CreateWordlistWithWords("Español Base", "es", 2, esWords); err != nil {
			return err
		}
		if _, err := s.CreateWordlistWithWords("English Base", "en", 1, enWords); err != nil {
			return err
		}
	}
	return nil
}

// GetSettings loads typed Settings merged over defaults.
func (s *Store) GetSettings() (config.Settings, error) {
	cfg := config.DefaultSettings()
	var raw string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = 'app_settings'`).Scan(&raw)
	if err == sql.ErrNoRows {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// SaveSettings persists Settings as JSON.
func (s *Store) SaveSettings(cfg config.Settings) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO settings(key, value) VALUES('app_settings', ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		string(raw),
	)
	return err
}

// ListSnippets returns all snippets ordered by category and trigger.
func (s *Store) ListSnippets() ([]expander.Snippet, error) {
	rows, err := s.db.Query(`
		SELECT id, trigger, description, category, content, options_json,
		       trigger_mode, case_mode, app_filter_mode, app_filter_list_json,
		       enabled, usage_count, updated_at,
		       attachment_path, attachment_any_app, auto_send_enter
		FROM snippets
		ORDER BY category COLLATE NOCASE, trigger COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []expander.Snippet
	for rows.Next() {
		var sn expander.Snippet
		var optsJSON, filterJSON string
		var enabledInt, anyAppInt, autoSendInt int
		if err := rows.Scan(
			&sn.ID, &sn.Trigger, &sn.Description, &sn.Category, &sn.Content, &optsJSON,
			&sn.TriggerMode, &sn.CaseMode, &sn.AppFilterMode, &filterJSON,
			&enabledInt, &sn.UsageCount, &sn.UpdatedAt,
			&sn.AttachmentPath, &anyAppInt, &autoSendInt,
		); err != nil {
			return nil, err
		}
		sn.Enabled = enabledInt != 0
		sn.AttachmentAnyApp = anyAppInt != 0
		sn.AutoSendEnter = autoSendInt != 0
		_ = json.Unmarshal([]byte(optsJSON), &sn.Options)
		_ = json.Unmarshal([]byte(filterJSON), &sn.AppFilterList)
		if sn.Options == nil {
			sn.Options = []string{}
		}
		if sn.AppFilterList == nil {
			sn.AppFilterList = []string{}
		}
		out = append(out, sn)
	}
	return out, rows.Err()
}

// SaveSnippet inserts or updates a snippet and returns the stored record.
func (s *Store) SaveSnippet(sn expander.Snippet) (expander.Snippet, error) {
	if sn.Category == "" {
		sn.Category = "General"
	}
	if sn.TriggerMode == "" {
		sn.TriggerMode = expander.TriggerSeparator
	}
	if sn.CaseMode == "" {
		sn.CaseMode = expander.CaseSmart
	}
	if sn.AppFilterMode == "" {
		sn.AppFilterMode = expander.FilterAll
	}
	if sn.Options == nil {
		sn.Options = []string{}
	}
	if sn.AppFilterList == nil {
		sn.AppFilterList = []string{}
	}

	optsJSON, err := json.Marshal(sn.Options)
	if err != nil {
		return sn, err
	}
	filterJSON, err := json.Marshal(sn.AppFilterList)
	if err != nil {
		return sn, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	sn.UpdatedAt = now
	enabledInt := boolToInt(sn.Enabled)
	anyAppInt := boolToInt(sn.AttachmentAnyApp)
	autoSendInt := boolToInt(sn.AutoSendEnter)

	if sn.ID > 0 {
		_, err = s.db.Exec(`
			UPDATE snippets
			SET trigger = ?, description = ?, category = ?, content = ?, options_json = ?,
			    trigger_mode = ?, case_mode = ?, app_filter_mode = ?, app_filter_list_json = ?,
			    enabled = ?, updated_at = ?,
			    attachment_path = ?, attachment_any_app = ?, auto_send_enter = ?
			WHERE id = ?`,
			sn.Trigger, sn.Description, sn.Category, sn.Content, string(optsJSON),
			sn.TriggerMode, sn.CaseMode, sn.AppFilterMode, string(filterJSON),
			enabledInt, now,
			sn.AttachmentPath, anyAppInt, autoSendInt, sn.ID,
		)
		return sn, err
	}

	res, err := s.db.Exec(`
		INSERT INTO snippets(
			trigger, description, category, content, options_json,
			trigger_mode, case_mode, app_filter_mode, app_filter_list_json,
			enabled, usage_count, updated_at,
			attachment_path, attachment_any_app, auto_send_enter
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sn.Trigger, sn.Description, sn.Category, sn.Content, string(optsJSON),
		sn.TriggerMode, sn.CaseMode, sn.AppFilterMode, string(filterJSON),
		enabledInt, sn.UsageCount, now,
		sn.AttachmentPath, anyAppInt, autoSendInt,
	)
	if err != nil {
		return sn, err
	}
	sn.ID, err = res.LastInsertId()
	return sn, err
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

// DeleteSnippet removes a snippet by ID.
func (s *Store) DeleteSnippet(id int64) error {
	_, err := s.db.Exec(`DELETE FROM snippets WHERE id = ?`, id)
	return err
}

// IncrementSnippetUsage bumps usage_count after a successful expansion.
func (s *Store) IncrementSnippetUsage(id int64) error {
	_, err := s.db.Exec(`UPDATE snippets SET usage_count = usage_count + 1 WHERE id = ?`, id)
	return err
}

// CreateWordlistWithWords creates or updates a named wordlist and bulk-inserts words.
func (s *Store) CreateWordlistWithWords(name, language string, priority int, words []string) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var wlID int64
	err = tx.QueryRow(`SELECT id FROM wordlists WHERE name = ?`, name).Scan(&wlID)
	if err == sql.ErrNoRows {
		res, insErr := tx.Exec(
			`INSERT INTO wordlists(name, language, enabled, priority) VALUES(?, ?, 1, ?)`,
			name, language, priority,
		)
		if insErr != nil {
			return 0, insErr
		}
		wlID, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO words(wordlist_id, word, word_lower, base_frequency)
		VALUES(?, ?, ?, ?)
		ON CONFLICT(wordlist_id, word_lower) DO UPDATE SET
			base_frequency = MAX(words.base_frequency, excluded.base_frequency)`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	total := len(words)
	for i, raw := range words {
		w := strings.TrimSpace(raw)
		if w == "" {
			continue
		}
		freq := int64(total - i)
		if freq < 1 {
			freq = 1
		}
		if _, err := stmt.Exec(wlID, w, strings.ToLower(w), freq); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return wlID, nil
}

// ListWordlists returns all configured Auto Complete dictionaries with word counts.
func (s *Store) ListWordlists() ([]Wordlist, error) {
	rows, err := s.db.Query(`
		SELECT w.id, w.name, w.language, w.enabled, w.priority, COUNT(wd.id)
		FROM wordlists w
		LEFT JOIN words wd ON wd.wordlist_id = w.id
		GROUP BY w.id
		ORDER BY w.priority DESC, w.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Wordlist
	for rows.Next() {
		var wl Wordlist
		var enabledInt int
		if err := rows.Scan(&wl.ID, &wl.Name, &wl.Language, &enabledInt, &wl.Priority, &wl.WordCount); err != nil {
			return nil, err
		}
		wl.Enabled = enabledInt != 0
		out = append(out, wl)
	}
	return out, rows.Err()
}

// SetWordlistEnabled enables or disables a dictionary.
func (s *Store) SetWordlistEnabled(id int64, enabled bool) error {
	val := 0
	if enabled {
		val = 1
	}
	_, err := s.db.Exec(`UPDATE wordlists SET enabled = ? WHERE id = ?`, val, id)
	return err
}

// DeleteWordlist deletes a dictionary and its words.
func (s *Store) DeleteWordlist(id int64) error {
	_, err := s.db.Exec(`DELETE FROM wordlists WHERE id = ?`, id)
	return err
}

// RecordLearnedWord increments frequency for a typed word and returns its new count.
func (s *Store) RecordLearnedWord(word string) (int64, error) {
	clean := strings.TrimSpace(word)
	lower := strings.ToLower(clean)
	now := time.Now().UTC().Format(time.RFC3339)

	var freq int64
	err := s.db.QueryRow(`
		INSERT INTO learned_words(word_lower, word, frequency, last_used_at)
		VALUES(?, ?, 1, ?)
		ON CONFLICT(word_lower) DO UPDATE SET
			frequency = learned_words.frequency + 1,
			last_used_at = excluded.last_used_at
		RETURNING frequency`, lower, clean, now).Scan(&freq)
	return freq, err
}

// ListLearnedWords lists learned words ordered by frequency descending.
func (s *Store) ListLearnedWords() ([]LearnedWord, error) {
	rows, err := s.db.Query(`
		SELECT word, frequency, last_used_at
		FROM learned_words
		ORDER BY frequency DESC, word COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LearnedWord
	for rows.Next() {
		var lw LearnedWord
		if err := rows.Scan(&lw.Word, &lw.Frequency, &lw.LastUsedAt); err != nil {
			return nil, err
		}
		out = append(out, lw)
	}
	return out, rows.Err()
}

// DeleteLearnedWord removes a learned word by exact or lowercase match.
func (s *Store) DeleteLearnedWord(word string) error {
	_, err := s.db.Exec(`DELETE FROM learned_words WHERE word_lower = ?`, strings.ToLower(strings.TrimSpace(word)))
	return err
}

// LoadActiveWords returns all enabled dictionary entries plus learned words meeting threshold.
func (s *Store) LoadActiveWords(learnThreshold int) ([]autocomplete.WordEntry, error) {
	var out []autocomplete.WordEntry

	rows, err := s.db.Query(`
		SELECT wd.id, wd.wordlist_id, wd.word, wd.base_frequency, wl.priority
		FROM words wd
		JOIN wordlists wl ON wl.id = wd.wordlist_id
		WHERE wl.enabled = 1`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var e autocomplete.WordEntry
		if err := rows.Scan(&e.ID, &e.WordlistID, &e.Word, &e.Frequency, &e.Priority); err != nil {
			_ = rows.Close()
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	if learnThreshold < 1 {
		learnThreshold = 1
	}
	lRows, err := s.db.Query(`SELECT word, frequency FROM learned_words WHERE frequency >= ?`, learnThreshold)
	if err != nil {
		return nil, err
	}
	defer lRows.Close()
	for lRows.Next() {
		var e autocomplete.WordEntry
		if err := lRows.Scan(&e.Word, &e.Frequency); err != nil {
			return nil, err
		}
		e.Learned = true
		e.Priority = 5
		out = append(out, e)
	}
	return out, lRows.Err()
}

// ExportJSON produces a full portable JSON snapshot of KeyFlow state.
func (s *Store) ExportJSON() ([]byte, error) {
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
	bundle := BackupBundle{
		Version:      1,
		ExportedAt:   time.Now().UTC().Format(time.RFC3339),
		Settings:     cfg,
		Snippets:     snippets,
		LearnedWords: learned,
	}
	return json.MarshalIndent(bundle, "", "  ")
}

// ImportJSON restores settings, snippets, and learned words from a backup JSON.
func (s *Store) ImportJSON(data []byte) (int, error) {
	var bundle BackupBundle
	if err := json.Unmarshal(data, &bundle); err != nil {
		return 0, err
	}
	if err := s.SaveSettings(bundle.Settings); err != nil {
		return 0, err
	}
	imported := 0
	for _, sn := range bundle.Snippets {
		sn.ID = 0
		if _, err := s.SaveSnippet(sn); err != nil {
			return imported, err
		}
		imported++
	}
	for _, lw := range bundle.LearnedWords {
		if lw.Word == "" {
			continue
		}
		_, err := s.db.Exec(`
			INSERT INTO learned_words(word_lower, word, frequency, last_used_at)
			VALUES(?, ?, ?, ?)
			ON CONFLICT(word_lower) DO UPDATE SET
				frequency = MAX(learned_words.frequency, excluded.frequency)`,
			strings.ToLower(lw.Word), lw.Word, lw.Frequency, lw.LastUsedAt,
		)
		if err != nil {
			return imported, err
		}
	}
	return imported, nil
}
