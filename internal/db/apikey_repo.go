package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"time"

	"loomy-gateway/internal/security"
)

const apiKeySelectCols = `id, name, key_prefix, key_hash, enabled, allowed_models_json,
	points_limit, points_used, request_count, prompt_tokens_used, completion_tokens_used,
	rpm_limit, ip_whitelist, account_group, expires_at, last_used_at, note, created_at, updated_at`

type CreateAPIKeyInput struct {
	Name          string
	AllowedModels []string
	PointsLimit   *int64
	RPMLimit      int
	IPWhitelist   string
	AccountGroup  string
	ExpiresAt     *int64
	Note          string
}

type UpdateAPIKeyInput struct {
	Name          *string
	Enabled       *bool
	AllowedModels *[]string
	PointsLimit   **int64
	RPMLimit      *int
	IPWhitelist   *string
	AccountGroup  *string
	ExpiresAt     **int64
	Note          *string
	ResetUsage    bool
}

func (s *Store) CreateAPIKey(in CreateAPIKeyInput) (*APIKey, string, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, "", errors.New("API Key 名称不能为空")
	}
	fullKey, prefix, hash, err := security.GenerateAPIKey()
	if err != nil {
		return nil, "", err
	}
	models := cleanStringSlice(in.AllowedModels)
	modelsJSON, _ := json.Marshal(models)
	now := time.Now().Unix()
	rpm := in.RPMLimit
	if rpm < 0 {
		rpm = 0
	}
	ipWL := strings.TrimSpace(in.IPWhitelist)
	accGrp := strings.TrimSpace(in.AccountGroup)
	note := strings.TrimSpace(in.Note)

	res, err := s.sqlDB.Exec(
		`INSERT INTO api_keys (
			name, key_prefix, key_hash, enabled, allowed_models_json,
			points_limit, points_used, request_count, prompt_tokens_used, completion_tokens_used,
			rpm_limit, ip_whitelist, account_group, expires_at, last_used_at, note, created_at, updated_at
		) VALUES (?, ?, ?, 1, ?, ?, 0, 0, 0, 0, ?, ?, ?, ?, 0, ?, ?, ?)`,
		name, prefix, hash, string(modelsJSON),
		in.PointsLimit, rpm, ipWL, accGrp, in.ExpiresAt, note, now, now,
	)
	if err != nil {
		return nil, "", err
	}
	id, _ := res.LastInsertId()
	return &APIKey{
		ID:            id,
		Name:          name,
		KeyPrefix:     prefix,
		KeyHash:       hash,
		Enabled:       true,
		AllowedModels: models,
		PointsLimit:   in.PointsLimit,
		RPMLimit:      rpm,
		IPWhitelist:   ipWL,
		AccountGroup:  accGrp,
		ExpiresAt:     in.ExpiresAt,
		Note:          note,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, fullKey, nil
}

func (s *Store) ListAPIKeys() ([]APIKey, error) {
	rows, err := s.sqlDB.Query(`SELECT ` + apiKeySelectCols + ` FROM api_keys ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]APIKey, 0)
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *k)
	}
	return out, rows.Err()
}

func (s *Store) GetAPIKeyByID(id int64) (*APIKey, error) {
	row := s.sqlDB.QueryRow(`SELECT `+apiKeySelectCols+` FROM api_keys WHERE id = ?`, id)
	k, err := scanAPIKey(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return k, err
}

func (s *Store) LookupAPIKeyBySecret(rawKey string) (*APIKey, error) {
	rawKey = strings.TrimSpace(strings.Trim(rawKey, `"'`))
	if rawKey == "" {
		return nil, nil
	}
	row := s.sqlDB.QueryRow(`SELECT `+apiKeySelectCols+` FROM api_keys WHERE key_hash = ?`, security.SHA256Hex(rawKey))
	k, err := scanAPIKey(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return k, err
}

func (s *Store) UpdateAPIKey(id int64, in UpdateAPIKeyInput) (*APIKey, error) {
	cur, err := s.GetAPIKeyByID(id)
	if err != nil {
		return nil, err
	}
	if cur == nil {
		return nil, errors.New("API Key 不存在")
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
		cur.Name = strings.TrimSpace(*in.Name)
	}
	if in.Enabled != nil {
		cur.Enabled = *in.Enabled
	}
	if in.AllowedModels != nil {
		cur.AllowedModels = cleanStringSlice(*in.AllowedModels)
	}
	if in.PointsLimit != nil {
		cur.PointsLimit = *in.PointsLimit
	}
	if in.RPMLimit != nil {
		rpm := *in.RPMLimit
		if rpm < 0 {
			rpm = 0
		}
		cur.RPMLimit = rpm
	}
	if in.IPWhitelist != nil {
		cur.IPWhitelist = strings.TrimSpace(*in.IPWhitelist)
	}
	if in.AccountGroup != nil {
		cur.AccountGroup = strings.TrimSpace(*in.AccountGroup)
	}
	if in.ExpiresAt != nil {
		cur.ExpiresAt = *in.ExpiresAt
	}
	if in.Note != nil {
		cur.Note = strings.TrimSpace(*in.Note)
	}
	if in.ResetUsage {
		cur.PointsUsed = 0
		cur.RequestCount = 0
		cur.PromptTokensUsed = 0
		cur.CompletionTokensUsed = 0
	}
	cur.UpdatedAt = time.Now().Unix()
	modelsJSON, _ := json.Marshal(cur.AllowedModels)
	_, err = s.sqlDB.Exec(
		`UPDATE api_keys SET
			name=?, enabled=?, allowed_models_json=?, points_limit=?,
			points_used=?, request_count=?, prompt_tokens_used=?, completion_tokens_used=?,
			rpm_limit=?, ip_whitelist=?, account_group=?, expires_at=?, note=?, updated_at=?
		 WHERE id=?`,
		cur.Name, boolToInt(cur.Enabled), string(modelsJSON), cur.PointsLimit,
		cur.PointsUsed, cur.RequestCount, cur.PromptTokensUsed, cur.CompletionTokensUsed,
		cur.RPMLimit, cur.IPWhitelist, cur.AccountGroup, cur.ExpiresAt, cur.Note, cur.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return cur, nil
}

// RotateAPIKey replaces the secret hash/prefix while preserving metadata and usage stats.
func (s *Store) RotateAPIKey(id int64) (*APIKey, string, error) {
	cur, err := s.GetAPIKeyByID(id)
	if err != nil {
		return nil, "", err
	}
	if cur == nil {
		return nil, "", errors.New("API Key 不存在")
	}
	fullKey, prefix, hash, err := security.GenerateAPIKey()
	if err != nil {
		return nil, "", err
	}
	now := time.Now().Unix()
	_, err = s.sqlDB.Exec(
		`UPDATE api_keys SET key_prefix=?, key_hash=?, updated_at=? WHERE id=?`,
		prefix, hash, now, id,
	)
	if err != nil {
		return nil, "", err
	}
	cur.KeyPrefix = prefix
	cur.KeyHash = hash
	cur.UpdatedAt = now
	return cur, fullKey, nil
}

func (s *Store) DeleteAPIKey(id int64) error {
	res, err := s.sqlDB.Exec(`DELETE FROM api_keys WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("API Key 不存在")
	}
	return nil
}

func (s *Store) RecordAPIKeyUsage(id int64, pointsConsumed, promptTokens, completionTokens int64) error {
	now := time.Now().Unix()
	if pointsConsumed < 0 {
		pointsConsumed = 0
	}
	if promptTokens < 0 {
		promptTokens = 0
	}
	if completionTokens < 0 {
		completionTokens = 0
	}
	_, err := s.sqlDB.Exec(
		`UPDATE api_keys SET
			request_count = request_count + 1,
			points_used = points_used + ?,
			prompt_tokens_used = prompt_tokens_used + ?,
			completion_tokens_used = completion_tokens_used + ?,
			last_used_at = ?, updated_at = ?
		 WHERE id = ?`,
		pointsConsumed, promptTokens, completionTokens, now, now, id,
	)
	return err
}

func (k *APIKey) AllowsModel(model string) bool {
	if len(k.AllowedModels) == 0 {
		return true
	}
	for _, m := range k.AllowedModels {
		if m == "*" || strings.EqualFold(m, model) {
			return true
		}
	}
	return false
}

// AllowsIP checks comma/newline separated IP or CIDR entries (empty whitelist allows all).
func (k *APIKey) AllowsIP(clientIP string) bool {
	wl := strings.TrimSpace(k.IPWhitelist)
	if wl == "" {
		return true
	}
	ip := net.ParseIP(strings.TrimSpace(clientIP))
	for _, raw := range strings.FieldsFunc(wl, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';' || r == ' '
	}) {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if entry == "*" {
			return true
		}
		if strings.Contains(entry, "/") {
			if _, cidr, err := net.ParseCIDR(entry); err == nil && ip != nil && cidr.Contains(ip) {
				return true
			}
		} else if strings.EqualFold(entry, strings.TrimSpace(clientIP)) {
			return true
		}
	}
	return false
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanAPIKey(r rowScanner) (*APIKey, error) {
	var k APIKey
	var enabledInt int
	var modelsJSON string
	var pointsLimit sql.NullInt64
	var expiresAt sql.NullInt64
	err := r.Scan(
		&k.ID, &k.Name, &k.KeyPrefix, &k.KeyHash, &enabledInt, &modelsJSON,
		&pointsLimit, &k.PointsUsed, &k.RequestCount, &k.PromptTokensUsed, &k.CompletionTokensUsed,
		&k.RPMLimit, &k.IPWhitelist, &k.AccountGroup, &expiresAt, &k.LastUsedAt,
		&k.Note, &k.CreatedAt, &k.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	k.Enabled = enabledInt != 0
	if pointsLimit.Valid {
		v := pointsLimit.Int64
		k.PointsLimit = &v
	}
	if expiresAt.Valid {
		v := expiresAt.Int64
		k.ExpiresAt = &v
	}
	_ = json.Unmarshal([]byte(modelsJSON), &k.AllowedModels)
	if k.AllowedModels == nil {
		k.AllowedModels = []string{}
	}
	return &k, nil
}

func cleanStringSlice(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
