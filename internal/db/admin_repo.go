package db

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"loomy-gateway/internal/security"
)

// EnsureInitialAdmin creates an initial admin if no admins exist.
// Returns (created, username, plainPassword, err).
func (s *Store) EnsureInitialAdmin(defaultUser, defaultPass string) (bool, string, string, error) {
	var count int
	if err := s.sqlDB.QueryRow("SELECT COUNT(*) FROM admins").Scan(&count); err != nil {
		return false, "", "", err
	}
	if count > 0 {
		return false, "", "", nil
	}
	user := strings.TrimSpace(defaultUser)
	if user == "" {
		user = "admin"
	}
	pass := strings.TrimSpace(defaultPass)
	if pass == "" {
		var err error
		pass, err = security.GenerateStrongPassword(16)
		if err != nil {
			return false, "", "", err
		}
	}
	hash, err := security.HashPassword(pass)
	if err != nil {
		return false, "", "", err
	}
	now := time.Now().Unix()
	_, err = s.sqlDB.Exec(
		`INSERT INTO admins (username, password_hash, token_version, created_at, updated_at) VALUES (?, ?, 1, ?, ?)`,
		user, hash, now, now,
	)
	if err != nil {
		return false, "", "", err
	}
	return true, user, pass, nil
}

func (s *Store) GetAdminByUsername(username string) (*Admin, error) {
	var a Admin
	err := s.sqlDB.QueryRow(
		`SELECT id, username, password_hash, token_version, last_login_at, last_login_ip, created_at, updated_at
		 FROM admins WHERE username = ?`, username,
	).Scan(&a.ID, &a.Username, &a.PasswordHash, &a.TokenVersion, &a.LastLoginAt, &a.LastLoginIP, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) GetAdminByID(id int64) (*Admin, error) {
	var a Admin
	err := s.sqlDB.QueryRow(
		`SELECT id, username, password_hash, token_version, last_login_at, last_login_ip, created_at, updated_at
		 FROM admins WHERE id = ?`, id,
	).Scan(&a.ID, &a.Username, &a.PasswordHash, &a.TokenVersion, &a.LastLoginAt, &a.LastLoginIP, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) RecordAdminLogin(adminID int64, ip string) error {
	now := time.Now().Unix()
	_, err := s.sqlDB.Exec(
		`UPDATE admins SET last_login_at = ?, last_login_ip = ?, updated_at = ? WHERE id = ?`,
		now, ip, now, adminID,
	)
	return err
}

func (s *Store) CreateAdminSession(adminID int64, ip, ua string, ttl time.Duration) (string, int64, error) {
	token, err := security.RandomToken(32)
	if err != nil {
		return "", 0, err
	}
	now := time.Now().Unix()
	exp := now + int64(ttl.Seconds())
	if len(ua) > 256 {
		ua = ua[:256]
	}
	_, err = s.sqlDB.Exec(
		`INSERT INTO admin_sessions (admin_id, token_hash, ip, user_agent, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		adminID, security.SHA256Hex(token), ip, ua, exp, now,
	)
	if err != nil {
		return "", 0, err
	}
	return token, exp, nil
}

func (s *Store) ValidateAdminSession(rawToken string) (*Admin, *AdminSession, error) {
	if rawToken == "" {
		return nil, nil, nil
	}
	now := time.Now().Unix()
	var sess AdminSession
	err := s.sqlDB.QueryRow(
		`SELECT id, admin_id, token_hash, ip, user_agent, expires_at, created_at
		 FROM admin_sessions WHERE token_hash = ? AND expires_at > ?`,
		security.SHA256Hex(rawToken), now,
	).Scan(&sess.ID, &sess.AdminID, &sess.TokenHash, &sess.IP, &sess.UserAgent, &sess.ExpiresAt, &sess.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	admin, err := s.GetAdminByID(sess.AdminID)
	if err != nil || admin == nil {
		return nil, nil, err
	}
	return admin, &sess, nil
}

func (s *Store) DeleteAdminSession(rawToken string) error {
	if rawToken == "" {
		return nil
	}
	_, err := s.sqlDB.Exec(`DELETE FROM admin_sessions WHERE token_hash = ?`, security.SHA256Hex(rawToken))
	return err
}

func (s *Store) UpdateAdminCredentials(adminID int64, newUsername, newPassword string) error {
	now := time.Now().Unix()
	tx, err := s.sqlDB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if strings.TrimSpace(newUsername) != "" {
		if _, err := tx.Exec(
			`UPDATE admins SET username = ?, updated_at = ? WHERE id = ?`,
			strings.TrimSpace(newUsername), now, adminID,
		); err != nil {
			return err
		}
	}
	if newPassword != "" {
		hash, err := security.HashPassword(newPassword)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(
			`UPDATE admins SET password_hash = ?, token_version = token_version + 1, updated_at = ? WHERE id = ?`,
			hash, now, adminID,
		); err != nil {
			return err
		}
		// Revoke all active sessions when password changes
		if _, err := tx.Exec(`DELETE FROM admin_sessions WHERE admin_id = ?`, adminID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ResetFirstAdminPassword(newUsername, newPassword string) (string, error) {
	var id int64
	var curUser string
	err := s.sqlDB.QueryRow(`SELECT id, username FROM admins ORDER BY id ASC LIMIT 1`).Scan(&id, &curUser)
	if errors.Is(err, sql.ErrNoRows) {
		_, u, _, err := s.EnsureInitialAdmin(newUsername, newPassword)
		return u, err
	}
	if err != nil {
		return "", err
	}
	targetUser := strings.TrimSpace(newUsername)
	if targetUser == "" {
		targetUser = curUser
	}
	if err := s.UpdateAdminCredentials(id, targetUser, newPassword); err != nil {
		return "", err
	}
	return targetUser, nil
}

func (s *Store) PurgeExpiredSessions() {
	_, _ = s.sqlDB.Exec(`DELETE FROM admin_sessions WHERE expires_at <= ?`, time.Now().Unix())
}
