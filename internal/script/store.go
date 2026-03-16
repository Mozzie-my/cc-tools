package script

import (
	"cc-tool/internal/database"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

func CreateScript(s *Script) error {
	db := database.DB()
	now := time.Now()
	stepsJSON, err := json.Marshal(s.Steps)
	if err != nil {
		return err
	}

	result, err := db.Exec(
		"INSERT INTO scripts (name, site_url, steps, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		s.Name, s.SiteURL, string(stepsJSON), now, now,
	)
	if err != nil {
		return err
	}
	s.ID, _ = result.LastInsertId()
	s.CreatedAt = &now
	s.UpdatedAt = &now
	return nil
}

func UpdateScript(s *Script) error {
	db := database.DB()
	stepsJSON, err := json.Marshal(s.Steps)
	if err != nil {
		return err
	}
	now := time.Now()
	_, err = db.Exec(
		"UPDATE scripts SET name = ?, site_url = ?, steps = ?, updated_at = ? WHERE id = ?",
		s.Name, s.SiteURL, string(stepsJSON), now, s.ID,
	)
	if err == nil {
		s.UpdatedAt = &now
	}
	return err
}

func DeleteScript(id int64) error {
	db := database.DB()
	_, err := db.Exec("DELETE FROM scripts WHERE id = ?", id)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM run_logs WHERE script_id = ?", id)
	return err
}

func GetScript(id int64) (*Script, error) {
	db := database.DB()
	var s Script
	var stepsJSON string
	var createdAt, updatedAt time.Time
	err := db.QueryRow(
		"SELECT id, name, site_url, steps, created_at, updated_at FROM scripts WHERE id = ?", id,
	).Scan(&s.ID, &s.Name, &s.SiteURL, &stepsJSON, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	s.CreatedAt = &createdAt
	s.UpdatedAt = &updatedAt
	if err := json.Unmarshal([]byte(stepsJSON), &s.Steps); err != nil {
		s.Steps = []Step{}
	}
	return &s, nil
}

func ListScripts() ([]Script, error) {
	db := database.DB()
	rows, err := db.Query("SELECT id, name, site_url, steps, created_at, updated_at FROM scripts ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scripts []Script
	for rows.Next() {
		var s Script
		var stepsJSON string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&s.ID, &s.Name, &s.SiteURL, &stepsJSON, &createdAt, &updatedAt); err != nil {
			continue
		}
		s.CreatedAt = &createdAt
		s.UpdatedAt = &updatedAt
		if err := json.Unmarshal([]byte(stepsJSON), &s.Steps); err != nil {
			s.Steps = []Step{}
		}
		scripts = append(scripts, s)
	}
	if scripts == nil {
		scripts = []Script{}
	}
	return scripts, rows.Err()
}

// ── Run Logs ────────────────────────────────────────────────

func InsertRunLog(log *RunLog) error {
	db := database.DB()
	now := time.Now()
	result, err := db.Exec(
		"INSERT INTO run_logs (script_id, card, status, message, created_at) VALUES (?, ?, ?, ?, ?)",
		log.ScriptID, log.Card, log.Status, log.Message, now,
	)
	if err != nil {
		return err
	}
	log.ID, _ = result.LastInsertId()
	log.CreatedAt = now
	return nil
}

func GetRunLogs(scriptID int64, limit, offset int) ([]RunLog, int, error) {
	db := database.DB()
	var total int
	var err error

	if scriptID > 0 {
		err = db.QueryRow("SELECT COUNT(*) FROM run_logs WHERE script_id = ?", scriptID).Scan(&total)
	} else {
		err = db.QueryRow("SELECT COUNT(*) FROM run_logs").Scan(&total)
	}
	if err != nil {
		return nil, 0, err
	}

	var rows *sql.Rows
	if scriptID > 0 {
		rows, err = db.Query(
			"SELECT id, script_id, card, status, message, created_at FROM run_logs WHERE script_id = ? ORDER BY id DESC LIMIT ? OFFSET ?",
			scriptID, limit, offset,
		)
	} else {
		rows, err = db.Query(
			"SELECT id, script_id, card, status, message, created_at FROM run_logs ORDER BY id DESC LIMIT ? OFFSET ?",
			limit, offset,
		)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []RunLog
	for rows.Next() {
		var l RunLog
		if err := rows.Scan(&l.ID, &l.ScriptID, &l.Card, &l.Status, &l.Message, &l.CreatedAt); err != nil {
			continue
		}
		logs = append(logs, l)
	}
	if logs == nil {
		logs = []RunLog{}
	}
	return logs, total, rows.Err()
}

func ClearRunLogs(scriptID int64) error {
	db := database.DB()
	if scriptID > 0 {
		_, err := db.Exec("DELETE FROM run_logs WHERE script_id = ?", scriptID)
		return err
	}
	_, err := db.Exec("DELETE FROM run_logs")
	return err
}

// GetRunLogStats returns success/failed counts for a script
func GetRunLogStats(scriptID int64) (total int, success int, failed int, err error) {
	db := database.DB()
	row := db.QueryRow(`
		SELECT
			COUNT(*) as total,
			SUM(CASE WHEN status='success' THEN 1 ELSE 0 END) as success,
			SUM(CASE WHEN status='failed' OR status='error' THEN 1 ELSE 0 END) as failed
		FROM run_logs WHERE script_id = ?
	`, scriptID)
	err = row.Scan(&total, &success, &failed)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("stats query failed: %w", err)
	}
	return
}
