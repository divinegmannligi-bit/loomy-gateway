package db

import (
	"strconv"
	"strings"
	"time"
)

func (s *Store) seedDefaultSettings() error {
	def := DefaultRuntimeSettings()
	kv := settingsToMap(def)
	now := time.Now().Unix()
	for k, v := range kv {
		if _, err := s.sqlDB.Exec(
			`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES (?, ?, ?)`,
			k, v, now,
		); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) GetRuntimeSettings() (RuntimeSettings, error) {
	st := DefaultRuntimeSettings()
	rows, err := s.sqlDB.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return st, err
	}
	defer rows.Close()

	m := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			m[k] = v
		}
	}
	if v := strings.TrimSpace(m["strategy"]); v == "balance" || v == "round_robin" || v == "lru" {
		st.Strategy = v
	}
	if v, err := strconv.Atoi(m["max_retries"]); err == nil && v >= 0 && v <= 10 {
		st.MaxRetries = v
	}
	if v, err := strconv.Atoi(m["cooldown_seconds"]); err == nil && v >= 10 && v <= 86400 {
		st.CooldownSeconds = v
	}
	if v, err := strconv.Atoi(m["circuit_breaker_threshold"]); err == nil && v >= 0 && v <= 50 {
		st.CircuitBreakerThreshold = v
	}
	if v, err := strconv.Atoi(m["session_renew_before_days"]); err == nil && v >= 1 && v <= 13 {
		st.SessionRenewBeforeDays = v
	}
	if v, err := strconv.Atoi(m["quota_refresh_minutes"]); err == nil && v >= 5 && v <= 1440 {
		st.QuotaRefreshMinutes = v
	}
	if v := strings.TrimSpace(m["default_model"]); v != "" {
		st.DefaultModel = v
	}
	if v, ok := m["strip_model_prefix"]; ok {
		st.StripModelPrefix = v == "true" || v == "1"
	}
	if v, ok := m["expose_alias_models"]; ok {
		st.ExposeAliasModels = v == "true" || v == "1"
	}
	if v := strings.TrimSpace(m["upstream"]); v != "" {
		st.Upstream = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(m["account_base"]); v != "" {
		st.AccountBase = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(m["account_appid"]); v != "" {
		st.AccountAppID = v
	}
	if v := strings.TrimSpace(m["loomy_version"]); v != "" {
		st.LoomyVersion = v
	}
	if v := strings.TrimSpace(m["identity_mode"]); v == "per_account" || v == "client" {
		st.IdentityMode = v
	}
	if v, ok := m["proxy"]; ok {
		st.Proxy = strings.TrimSpace(v)
	}
	if v, err := strconv.Atoi(m["timeout_seconds"]); err == nil && v >= 30 && v <= 3600 {
		st.TimeoutSeconds = v
	}
	if v, err := strconv.Atoi(m["log_retention_days"]); err == nil && v >= 1 && v <= 365 {
		st.LogRetentionDays = v
	}

	// Alerts
	if v, ok := m["alert_enabled"]; ok {
		st.AlertEnabled = v == "true" || v == "1"
	}
	if v, ok := m["alert_webhook_url"]; ok {
		st.AlertWebhookURL = strings.TrimSpace(v)
	}
	if v, ok := m["alert_telegram_bot_token"]; ok {
		st.AlertTelegramBotToken = strings.TrimSpace(v)
	}
	if v, ok := m["alert_telegram_chat_id"]; ok {
		st.AlertTelegramChatID = strings.TrimSpace(v)
	}
	if v, err := strconv.ParseInt(m["alert_low_points"], 10, 64); err == nil && v >= 0 {
		st.AlertLowPoints = v
	}
	if v, err := strconv.Atoi(m["alert_min_usable"]); err == nil && v >= 0 {
		st.AlertMinUsable = v
	}
	if v, err := strconv.Atoi(m["alert_cooldown_minutes"]); err == nil && v >= 1 && v <= 1440 {
		st.AlertCooldownMinutes = v
	}
	return st, nil
}

func (s *Store) SaveRuntimeSettings(st RuntimeSettings) (RuntimeSettings, error) {
	def := DefaultRuntimeSettings()
	if st.Strategy != "balance" && st.Strategy != "round_robin" && st.Strategy != "lru" {
		st.Strategy = def.Strategy
	}
	if st.MaxRetries < 0 {
		st.MaxRetries = 0
	}
	if st.MaxRetries > 10 {
		st.MaxRetries = 10
	}
	if st.CooldownSeconds < 10 {
		st.CooldownSeconds = 10
	}
	if st.CircuitBreakerThreshold < 0 {
		st.CircuitBreakerThreshold = 0
	}
	if st.CircuitBreakerThreshold > 50 {
		st.CircuitBreakerThreshold = 50
	}
	if st.SessionRenewBeforeDays < 1 || st.SessionRenewBeforeDays > 13 {
		st.SessionRenewBeforeDays = def.SessionRenewBeforeDays
	}
	if st.QuotaRefreshMinutes < 5 {
		st.QuotaRefreshMinutes = 5
	}
	if strings.TrimSpace(st.DefaultModel) == "" {
		st.DefaultModel = def.DefaultModel
	}
	if strings.TrimSpace(st.Upstream) == "" {
		st.Upstream = def.Upstream
	}
	st.Upstream = strings.TrimRight(strings.TrimSpace(st.Upstream), "/")
	if strings.TrimSpace(st.AccountBase) == "" {
		st.AccountBase = def.AccountBase
	}
	st.AccountBase = strings.TrimRight(strings.TrimSpace(st.AccountBase), "/")
	if strings.TrimSpace(st.AccountAppID) == "" {
		st.AccountAppID = def.AccountAppID
	}
	if strings.TrimSpace(st.LoomyVersion) == "" {
		st.LoomyVersion = def.LoomyVersion
	}
	if st.IdentityMode != "per_account" && st.IdentityMode != "client" {
		st.IdentityMode = def.IdentityMode
	}
	st.Proxy = strings.TrimSpace(st.Proxy)
	if st.TimeoutSeconds < 30 || st.TimeoutSeconds > 3600 {
		st.TimeoutSeconds = def.TimeoutSeconds
	}
	if st.LogRetentionDays < 1 || st.LogRetentionDays > 365 {
		st.LogRetentionDays = def.LogRetentionDays
	}
	st.AlertWebhookURL = strings.TrimSpace(st.AlertWebhookURL)
	st.AlertTelegramBotToken = strings.TrimSpace(st.AlertTelegramBotToken)
	st.AlertTelegramChatID = strings.TrimSpace(st.AlertTelegramChatID)
	if st.AlertLowPoints < 0 {
		st.AlertLowPoints = 0
	}
	if st.AlertMinUsable < 0 {
		st.AlertMinUsable = 0
	}
	if st.AlertCooldownMinutes < 1 {
		st.AlertCooldownMinutes = 30
	}

	tx, err := s.sqlDB.Begin()
	if err != nil {
		return st, err
	}
	defer tx.Rollback()

	now := time.Now().Unix()
	for k, v := range settingsToMap(st) {
		if _, err := tx.Exec(
			`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at`,
			k, v, now,
		); err != nil {
			return st, err
		}
	}
	if err := tx.Commit(); err != nil {
		return st, err
	}
	return st, nil
}

func settingsToMap(st RuntimeSettings) map[string]string {
	return map[string]string{
		"strategy":                  st.Strategy,
		"max_retries":               strconv.Itoa(st.MaxRetries),
		"cooldown_seconds":          strconv.Itoa(st.CooldownSeconds),
		"circuit_breaker_threshold": strconv.Itoa(st.CircuitBreakerThreshold),
		"session_renew_before_days": strconv.Itoa(st.SessionRenewBeforeDays),
		"quota_refresh_minutes":     strconv.Itoa(st.QuotaRefreshMinutes),
		"default_model":             st.DefaultModel,
		"strip_model_prefix":        strconv.FormatBool(st.StripModelPrefix),
		"expose_alias_models":       strconv.FormatBool(st.ExposeAliasModels),
		"upstream":                  st.Upstream,
		"account_base":              st.AccountBase,
		"account_appid":             st.AccountAppID,
		"loomy_version":             st.LoomyVersion,
		"identity_mode":             st.IdentityMode,
		"proxy":                     st.Proxy,
		"timeout_seconds":           strconv.Itoa(st.TimeoutSeconds),
		"log_retention_days":        strconv.Itoa(st.LogRetentionDays),
		"alert_enabled":             strconv.FormatBool(st.AlertEnabled),
		"alert_webhook_url":         st.AlertWebhookURL,
		"alert_telegram_bot_token":  st.AlertTelegramBotToken,
		"alert_telegram_chat_id":    st.AlertTelegramChatID,
		"alert_low_points":          strconv.FormatInt(st.AlertLowPoints, 10),
		"alert_min_usable":          strconv.Itoa(st.AlertMinUsable),
		"alert_cooldown_minutes":    strconv.Itoa(st.AlertCooldownMinutes),
	}
}
