// Package services implements structured JSON logging with secret redaction and lpost.run failure snapshots.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"lpost/internal/models"
)

var sensitiveKeys = []string{"password", "secret", "token", "authorization", "jwt", "apikey", "api_key"}

// LoggerService emits structured JSON log lines and writes reproducible lpost.run failure snapshots.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
type LoggerService struct {
	mu           sync.Mutex
	logsDir      string
	snapshotsDir string
}

// NewLoggerService prepares log and failure-snapshot directories under baseDir.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func NewLoggerService(baseDir string) *LoggerService {
	logsDir := filepath.Join(baseDir, "logs")
	snapshotsDir := filepath.Join(logsDir, "snapshots")
	_ = os.MkdirAll(snapshotsDir, 0o755)
	return &LoggerService{
		logsDir:      logsDir,
		snapshotsDir: snapshotsDir,
	}
}

// LogEvent appends a redacted structured JSON entry to the daily operational log file.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LoggerService) LogEvent(level, operation string, fields map[string]any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now().UTC()
	entry := map[string]any{
		"timestamp": now.Format(time.RFC3339Nano),
		"level":     level,
		"operation": operation,
		"fields":    RedactMap(fields),
	}

	line, err := json.Marshal(entry)
	if err != nil {
		return
	}

	logPath := filepath.Join(l.logsDir, fmt.Sprintf("lpost-%s.jsonl", now.Format("2006-01-02")))
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

// WriteFailureSnapshot persists a redacted lpost.run JSON artifact for reproducible debugging.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func (l *LoggerService) WriteFailureSnapshot(operation, projectID, baseURL string, err error, details map[string]any) string {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now().UTC()
	errText := ""
	if err != nil {
		errText = err.Error()
	}

	snapshot := models.RunSnapshot{
		Kind:          models.KindRun,
		SchemaVersion: models.SchemaVersion,
		Timestamp:     now.Format(time.RFC3339Nano),
		Operation:     operation,
		ProjectID:     projectID,
		BaseURL:       baseURL,
		Success:       err == nil,
		Error:         errText,
		Details:       RedactMap(details),
	}

	raw, mErr := json.MarshalIndent(snapshot, "", "  ")
	if mErr != nil {
		return ""
	}

	safeOp := models.SlugifyName(operation)
	if safeOp == "" {
		safeOp = "op"
	}
	fileName := fmt.Sprintf("%s-%s.lpost.run.json", now.Format("20060102-150405"), safeOp)
	fullPath := filepath.Join(l.snapshotsDir, fileName)
	if wErr := os.WriteFile(fullPath, raw, 0o644); wErr != nil {
		return ""
	}
	return fullPath
}

// RedactMap recursively masks values whose keys match known credential or token identifiers.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func RedactMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		lower := strings.ToLower(k)
		if isSensitiveKey(lower) {
			out[k] = "[REDACTED]"
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			out[k] = RedactMap(nested)
			continue
		}
		out[k] = v
	}
	return out
}

// isSensitiveKey reports whether a log field key likely carries secrets or credentials.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
func isSensitiveKey(lowerKey string) bool {
	for _, marker := range sensitiveKeys {
		if strings.Contains(lowerKey, marker) {
			return true
		}
	}
	return false
}
