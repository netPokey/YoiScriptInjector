package main

import (
	"database/sql"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

// Script 脚本模型
type Script struct {
	ID        int64     `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	URLMatch  string    `json:"url_match"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserSettings 用户设置
type UserSettings struct {
	UserID        string `json:"user_id"`
	GlobalEnabled bool   `json:"global_enabled"`
}

// InitDB 初始化数据库
func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./scripts.db")
	if err != nil {
		return err
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS scripts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		name TEXT NOT NULL,
		content TEXT,
		url_match TEXT NOT NULL,
		enabled INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_user_id ON scripts(user_id);
	
	CREATE TABLE IF NOT EXISTS user_settings (
		user_id TEXT PRIMARY KEY,
		global_enabled INTEGER DEFAULT 1
	);
	`
	_, err = db.Exec(createTable)
	return err
}

// GetUserSettings 获取用户设置
func GetUserSettings(userID string) (*UserSettings, error) {
	var enabled int
	err := db.QueryRow("SELECT global_enabled FROM user_settings WHERE user_id = ?", userID).Scan(&enabled)
	if err == sql.ErrNoRows {
		// 默认启用
		return &UserSettings{UserID: userID, GlobalEnabled: true}, nil
	}
	if err != nil {
		return nil, err
	}
	return &UserSettings{UserID: userID, GlobalEnabled: enabled == 1}, nil
}

// SetUserGlobalEnabled 设置用户全局开关
func SetUserGlobalEnabled(userID string, enabled bool) error {
	_, err := db.Exec(`
		INSERT INTO user_settings (user_id, global_enabled) VALUES (?, ?)
		ON CONFLICT(user_id) DO UPDATE SET global_enabled = ?`,
		userID, boolToInt(enabled), boolToInt(enabled))
	return err
}

// GetScriptsByUser 获取用户的所有脚本
func GetScriptsByUser(userID string) ([]Script, error) {
	rows, err := db.Query(`
		SELECT id, user_id, name, content, url_match, enabled, created_at, updated_at 
		FROM scripts WHERE user_id = ? ORDER BY id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scripts []Script
	for rows.Next() {
		var s Script
		var enabled int
		err := rows.Scan(&s.ID, &s.UserID, &s.Name, &s.Content, &s.URLMatch, &enabled, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		s.Enabled = enabled == 1
		scripts = append(scripts, s)
	}
	return scripts, nil
}

// GetEnabledScriptsByUser 获取用户启用的脚本
func GetEnabledScriptsByUser(userID string) ([]Script, error) {
	rows, err := db.Query(`
		SELECT id, user_id, name, content, url_match, enabled, created_at, updated_at 
		FROM scripts WHERE user_id = ? AND enabled = 1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scripts []Script
	for rows.Next() {
		var s Script
		var enabled int
		err := rows.Scan(&s.ID, &s.UserID, &s.Name, &s.Content, &s.URLMatch, &enabled, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		s.Enabled = enabled == 1
		scripts = append(scripts, s)
	}
	return scripts, nil
}

// CreateScript 创建脚本
func CreateScript(s *Script) error {
	result, err := db.Exec(`
		INSERT INTO scripts (user_id, name, content, url_match, enabled) 
		VALUES (?, ?, ?, ?, ?)`,
		s.UserID, s.Name, s.Content, s.URLMatch, boolToInt(s.Enabled))
	if err != nil {
		return err
	}
	s.ID, _ = result.LastInsertId()
	return nil
}

// UpdateScript 更新脚本
func UpdateScript(s *Script) error {
	_, err := db.Exec(`
		UPDATE scripts SET name = ?, content = ?, url_match = ?, enabled = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ? AND user_id = ?`,
		s.Name, s.Content, s.URLMatch, boolToInt(s.Enabled), s.ID, s.UserID)
	return err
}

// DeleteScript 删除脚本
func DeleteScript(id int64, userID string) error {
	_, err := db.Exec("DELETE FROM scripts WHERE id = ? AND user_id = ?", id, userID)
	return err
}

// GetScriptByID 根据ID获取脚本
func GetScriptByID(id int64, userID string) (*Script, error) {
	var s Script
	var enabled int
	err := db.QueryRow(`
		SELECT id, user_id, name, content, url_match, enabled, created_at, updated_at 
		FROM scripts WHERE id = ? AND user_id = ?`, id, userID).
		Scan(&s.ID, &s.UserID, &s.Name, &s.Content, &s.URLMatch, &enabled, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	s.Enabled = enabled == 1
	return &s, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
