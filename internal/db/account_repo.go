package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const accountSelectCols = `id, name, phone, userid, nickname, password_enc, session_enc, enabled,
	group_name, priority, proxy_url, expire_at, obtained_at,
	identity_json, balance, daily_balance, available, quota_updated_at, cooldown_until,
	last_used_at, request_count, points_used, failure_count, consecutive_failures, circuit_broken,
	last_error, created_at, updated_at`

func (s *Store) ListAccounts() ([]*Account, error) {
	rows, err := s.sqlDB.Query(`SELECT ` + accountSelectCols + ` FROM accounts ORDER BY priority DESC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*Account, 0)
	for rows.Next() {
		a, err := s.scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) GetAccountByID(id int64) (*Account, error) {
	row := s.sqlDB.QueryRow(`SELECT `+accountSelectCols+` FROM accounts WHERE id = ?`, id)
	a, err := s.scanAccount(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return a, err
}

func (s *Store) CreateAccount(acc *Account) error {
	acc.Name = strings.TrimSpace(acc.Name)
	if acc.Name == "" {
		return errors.New("账号名称不能为空")
	}
	if strings.TrimSpace(acc.GroupName) == "" {
		acc.GroupName = "default"
	} else {
		acc.GroupName = strings.TrimSpace(acc.GroupName)
	}
	acc.ProxyURL = strings.TrimSpace(acc.ProxyURL)

	pwdEnc, err := s.cipher.Encrypt(acc.Password)
	if err != nil {
		return fmt.Errorf("encrypt password: %w", err)
	}
	sessEnc, err := s.cipher.Encrypt(acc.Session)
	if err != nil {
		return fmt.Errorf("encrypt session: %w", err)
	}
	identJSON, _ := json.Marshal(acc.Identity)
	now := time.Now().Unix()
	if acc.CreatedAt == 0 {
		acc.CreatedAt = now
	}
	acc.UpdatedAt = now
	enabledInt := boolToInt(acc.Enabled)
	cbInt := boolToInt(acc.CircuitBroken)

	res, err := s.sqlDB.Exec(
		`INSERT INTO accounts (
			name, phone, userid, nickname, password_enc, session_enc, enabled,
			group_name, priority, proxy_url, expire_at, obtained_at,
			identity_json, balance, daily_balance, available, quota_updated_at, cooldown_until,
			last_used_at, request_count, points_used, failure_count, consecutive_failures, circuit_broken,
			last_error, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		acc.Name, acc.Phone, acc.UserID, acc.Nickname, pwdEnc, sessEnc, enabledInt,
		acc.GroupName, acc.Priority, acc.ProxyURL, acc.ExpireAt, acc.ObtainedAt,
		string(identJSON), acc.Balance, acc.DailyBalance, acc.Available, acc.QuotaUpdatedAt, acc.CooldownUntil,
		acc.LastUsedAt, acc.RequestCount, acc.PointsUsed, acc.FailureCount, acc.ConsecutiveFailures, cbInt,
		acc.LastError, acc.CreatedAt, acc.UpdatedAt,
	)
	if err != nil {
		return err
	}
	acc.ID, _ = res.LastInsertId()
	return nil
}

func (s *Store) SaveAccount(acc *Account) error {
	if strings.TrimSpace(acc.GroupName) == "" {
		acc.GroupName = "default"
	} else {
		acc.GroupName = strings.TrimSpace(acc.GroupName)
	}
	acc.ProxyURL = strings.TrimSpace(acc.ProxyURL)

	pwdEnc, err := s.cipher.Encrypt(acc.Password)
	if err != nil {
		return fmt.Errorf("encrypt password: %w", err)
	}
	sessEnc, err := s.cipher.Encrypt(acc.Session)
	if err != nil {
		return fmt.Errorf("encrypt session: %w", err)
	}
	identJSON, _ := json.Marshal(acc.Identity)
	acc.UpdatedAt = time.Now().Unix()
	_, err = s.sqlDB.Exec(
		`UPDATE accounts SET
			name=?, phone=?, userid=?, nickname=?, password_enc=?, session_enc=?, enabled=?,
			group_name=?, priority=?, proxy_url=?, expire_at=?, obtained_at=?,
			identity_json=?, balance=?, daily_balance=?, available=?, quota_updated_at=?, cooldown_until=?,
			last_used_at=?, request_count=?, points_used=?, failure_count=?, consecutive_failures=?, circuit_broken=?,
			last_error=?, updated_at=?
		 WHERE id=?`,
		acc.Name, acc.Phone, acc.UserID, acc.Nickname, pwdEnc, sessEnc, boolToInt(acc.Enabled),
		acc.GroupName, acc.Priority, acc.ProxyURL, acc.ExpireAt, acc.ObtainedAt,
		string(identJSON), acc.Balance, acc.DailyBalance, acc.Available, acc.QuotaUpdatedAt, acc.CooldownUntil,
		acc.LastUsedAt, acc.RequestCount, acc.PointsUsed, acc.FailureCount, acc.ConsecutiveFailures, boolToInt(acc.CircuitBroken),
		acc.LastError, acc.UpdatedAt, acc.ID,
	)
	return err
}

func (s *Store) DeleteAccount(id int64) error {
	res, err := s.sqlDB.Exec(`DELETE FROM accounts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("账号不存在")
	}
	return nil
}

func (s *Store) scanAccount(r rowScanner) (*Account, error) {
	var a Account
	var pwdEnc, sessEnc, identJSON string
	var enabledInt, cbInt int
	var bal, dbal, avail sql.NullInt64

	err := r.Scan(
		&a.ID, &a.Name, &a.Phone, &a.UserID, &a.Nickname, &pwdEnc, &sessEnc, &enabledInt,
		&a.GroupName, &a.Priority, &a.ProxyURL, &a.ExpireAt, &a.ObtainedAt,
		&identJSON, &bal, &dbal, &avail, &a.QuotaUpdatedAt, &a.CooldownUntil,
		&a.LastUsedAt, &a.RequestCount, &a.PointsUsed, &a.FailureCount, &a.ConsecutiveFailures, &cbInt,
		&a.LastError, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.Enabled = enabledInt != 0
	a.CircuitBroken = cbInt != 0
	if a.GroupName == "" {
		a.GroupName = "default"
	}
	if bal.Valid {
		v := bal.Int64
		a.Balance = &v
	}
	if dbal.Valid {
		v := dbal.Int64
		a.DailyBalance = &v
	}
	if avail.Valid {
		v := avail.Int64
		a.Available = &v
	}
	if identJSON != "" {
		_ = json.Unmarshal([]byte(identJSON), &a.Identity)
	}
	if pwdEnc != "" {
		plain, err := s.cipher.Decrypt(pwdEnc)
		if err != nil {
			return nil, fmt.Errorf("decrypt password for account %d: %w", a.ID, err)
		}
		a.Password = plain
	}
	if sessEnc != "" {
		plain, err := s.cipher.Decrypt(sessEnc)
		if err != nil {
			return nil, fmt.Errorf("decrypt session for account %d: %w", a.ID, err)
		}
		a.Session = plain
	}
	return &a, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
