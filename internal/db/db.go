package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"loomy-gateway/internal/security"
)

type Store struct {
	sqlDB  *sql.DB
	cipher *security.Cipher
}

func Open(dbPath string, cipher *security.Cipher) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)", dbPath)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	_ = os.Chmod(dbPath, 0o600)

	s := &Store{sqlDB: sqlDB, cipher: cipher}
	if err := s.migrate(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.sqlDB.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS admins (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	token_version INTEGER NOT NULL DEFAULT 1,
	last_login_at INTEGER NOT NULL DEFAULT 0,
	last_login_ip TEXT NOT NULL DEFAULT '',
	created_at    INTEGER NOT NULL,
	updated_at    INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS admin_sessions (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	admin_id    INTEGER NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
	token_hash  TEXT NOT NULL UNIQUE,
	ip          TEXT NOT NULL DEFAULT '',
	user_agent  TEXT NOT NULL DEFAULT '',
	expires_at  INTEGER NOT NULL,
	created_at  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_admin_sessions_expires ON admin_sessions(expires_at);

CREATE TABLE IF NOT EXISTS api_keys (
	id                     INTEGER PRIMARY KEY AUTOINCREMENT,
	name                   TEXT NOT NULL,
	key_prefix             TEXT NOT NULL,
	key_hash               TEXT NOT NULL UNIQUE,
	enabled                INTEGER NOT NULL DEFAULT 1,
	allowed_models_json    TEXT NOT NULL DEFAULT '[]',
	points_limit           INTEGER,
	points_used            INTEGER NOT NULL DEFAULT 0,
	request_count          INTEGER NOT NULL DEFAULT 0,
	prompt_tokens_used     INTEGER NOT NULL DEFAULT 0,
	completion_tokens_used INTEGER NOT NULL DEFAULT 0,
	rpm_limit              INTEGER NOT NULL DEFAULT 0,
	ip_whitelist           TEXT NOT NULL DEFAULT '',
	account_group          TEXT NOT NULL DEFAULT '',
	expires_at             INTEGER,
	last_used_at           INTEGER NOT NULL DEFAULT 0,
	note                   TEXT NOT NULL DEFAULT '',
	created_at             INTEGER NOT NULL,
	updated_at             INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_api_keys_enabled ON api_keys(enabled);

CREATE TABLE IF NOT EXISTS accounts (
	id                   INTEGER PRIMARY KEY AUTOINCREMENT,
	name                 TEXT NOT NULL UNIQUE,
	phone                TEXT NOT NULL DEFAULT '',
	userid               TEXT NOT NULL DEFAULT '',
	nickname             TEXT NOT NULL DEFAULT '',
	password_enc         TEXT NOT NULL DEFAULT '',
	session_enc          TEXT NOT NULL DEFAULT '',
	enabled              INTEGER NOT NULL DEFAULT 1,
	group_name           TEXT NOT NULL DEFAULT 'default',
	priority             INTEGER NOT NULL DEFAULT 0,
	proxy_url            TEXT NOT NULL DEFAULT '',
	expire_at            INTEGER NOT NULL DEFAULT 0,
	obtained_at          INTEGER NOT NULL DEFAULT 0,
	identity_json        TEXT NOT NULL DEFAULT '{}',
	balance              INTEGER,
	daily_balance        INTEGER,
	available            INTEGER,
	quota_updated_at     INTEGER NOT NULL DEFAULT 0,
	cooldown_until       INTEGER NOT NULL DEFAULT 0,
	last_used_at         INTEGER NOT NULL DEFAULT 0,
	request_count        INTEGER NOT NULL DEFAULT 0,
	points_used          INTEGER NOT NULL DEFAULT 0,
	failure_count        INTEGER NOT NULL DEFAULT 0,
	consecutive_failures INTEGER NOT NULL DEFAULT 0,
	circuit_broken       INTEGER NOT NULL DEFAULT 0,
	last_error           TEXT NOT NULL DEFAULT '',
	created_at           INTEGER NOT NULL,
	updated_at           INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_accounts_enabled ON accounts(enabled);
CREATE INDEX IF NOT EXISTS idx_accounts_userid ON accounts(userid);

CREATE TABLE IF NOT EXISTS model_mappings (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	source_model TEXT NOT NULL UNIQUE,
	target_model TEXT NOT NULL,
	enabled      INTEGER NOT NULL DEFAULT 1,
	note         TEXT NOT NULL DEFAULT '',
	created_at   INTEGER NOT NULL,
	updated_at   INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS model_prompts (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	model_pattern TEXT NOT NULL UNIQUE,
	system_prompt TEXT NOT NULL,
	inject_mode   TEXT NOT NULL DEFAULT 'prepend',
	enabled       INTEGER NOT NULL DEFAULT 1,
	note          TEXT NOT NULL DEFAULT '',
	created_at    INTEGER NOT NULL,
	updated_at    INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS request_logs (
	id                INTEGER PRIMARY KEY AUTOINCREMENT,
	request_id        TEXT NOT NULL DEFAULT '',
	created_at        INTEGER NOT NULL,
	api_key_id        INTEGER,
	api_key_name      TEXT NOT NULL DEFAULT '',
	account_id        INTEGER,
	account_name      TEXT NOT NULL DEFAULT '',
	dialect           TEXT NOT NULL DEFAULT 'openai',
	requested_model   TEXT NOT NULL DEFAULT '',
	model             TEXT NOT NULL DEFAULT '',
	stream            INTEGER NOT NULL DEFAULT 0,
	status_code       INTEGER NOT NULL DEFAULT 0,
	latency_ms        INTEGER NOT NULL DEFAULT 0,
	ttft_ms           INTEGER NOT NULL DEFAULT 0,
	retry_count       INTEGER NOT NULL DEFAULT 0,
	prompt_tokens     INTEGER NOT NULL DEFAULT 0,
	completion_tokens INTEGER NOT NULL DEFAULT 0,
	reasoning_tokens  INTEGER NOT NULL DEFAULT 0,
	points_consumed   INTEGER NOT NULL DEFAULT 0,
	client_ip         TEXT NOT NULL DEFAULT '',
	error_msg         TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_request_logs_created ON request_logs(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_request_logs_model ON request_logs(model);
CREATE INDEX IF NOT EXISTS idx_request_logs_apikey ON request_logs(api_key_id);
CREATE INDEX IF NOT EXISTS idx_request_logs_status ON request_logs(status_code);

CREATE TABLE IF NOT EXISTS settings (
	key        TEXT PRIMARY KEY,
	value      TEXT NOT NULL,
	updated_at INTEGER NOT NULL
);
`
	if _, err := s.sqlDB.Exec(schema); err != nil {
		return err
	}

	// Non-destructive column upgrades for existing v1 databases
	alters := []struct {
		table string
		col   string
		def   string
	}{
		{"api_keys", "prompt_tokens_used", "INTEGER NOT NULL DEFAULT 0"},
		{"api_keys", "completion_tokens_used", "INTEGER NOT NULL DEFAULT 0"},
		{"api_keys", "rpm_limit", "INTEGER NOT NULL DEFAULT 0"},
		{"api_keys", "ip_whitelist", "TEXT NOT NULL DEFAULT ''"},
		{"api_keys", "account_group", "TEXT NOT NULL DEFAULT ''"},
		{"accounts", "group_name", "TEXT NOT NULL DEFAULT 'default'"},
		{"accounts", "priority", "INTEGER NOT NULL DEFAULT 0"},
		{"accounts", "proxy_url", "TEXT NOT NULL DEFAULT ''"},
		{"accounts", "consecutive_failures", "INTEGER NOT NULL DEFAULT 0"},
		{"accounts", "circuit_broken", "INTEGER NOT NULL DEFAULT 0"},
		{"request_logs", "request_id", "TEXT NOT NULL DEFAULT ''"},
		{"request_logs", "requested_model", "TEXT NOT NULL DEFAULT ''"},
		{"request_logs", "ttft_ms", "INTEGER NOT NULL DEFAULT 0"},
		{"request_logs", "retry_count", "INTEGER NOT NULL DEFAULT 0"},
	}
	for _, a := range alters {
		if err := s.ensureColumn(a.table, a.col, a.def); err != nil {
			return err
		}
	}

	_, _ = s.sqlDB.Exec(`CREATE INDEX IF NOT EXISTS idx_request_logs_reqid ON request_logs(request_id)`)
	_, _ = s.sqlDB.Exec(`CREATE INDEX IF NOT EXISTS idx_accounts_group ON accounts(group_name)`)

	return s.seedDefaultSettings()
}

func (s *Store) ensureColumn(table, col, colDef string) error {
	rows, err := s.sqlDB.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err == nil {
			if strings.EqualFold(name, col) {
				return nil
			}
		}
	}
	_, err = s.sqlDB.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, col, colDef))
	return err
}
