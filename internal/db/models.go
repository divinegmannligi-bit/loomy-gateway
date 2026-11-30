package db

import (
	"time"

	"loomy-gateway/internal/loomy"
)

type Admin struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	TokenVersion int64  `json:"token_version"`
	LastLoginAt  int64  `json:"last_login_at"`
	LastLoginIP  string `json:"last_login_ip"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
}

type AdminSession struct {
	ID        int64  `json:"id"`
	AdminID   int64  `json:"admin_id"`
	TokenHash string `json:"-"`
	IP        string `json:"ip"`
	UserAgent string `json:"user_agent"`
	ExpiresAt int64  `json:"expires_at"`
	CreatedAt int64  `json:"created_at"`
}

type APIKey struct {
	ID                   int64    `json:"id"`
	Name                 string   `json:"name"`
	KeyPrefix            string   `json:"key_prefix"`
	KeyHash              string   `json:"-"`
	Enabled              bool     `json:"enabled"`
	AllowedModels        []string `json:"allowed_models"`
	PointsLimit          *int64   `json:"points_limit"`
	PointsUsed           int64    `json:"points_used"`
	RequestCount         int64    `json:"request_count"`
	PromptTokensUsed     int64    `json:"prompt_tokens_used"`
	CompletionTokensUsed int64    `json:"completion_tokens_used"`
	RPMLimit             int      `json:"rpm_limit"`
	IPWhitelist          string   `json:"ip_whitelist"`
	AccountGroup         string   `json:"account_group"`
	ExpiresAt            *int64   `json:"expires_at"`
	LastUsedAt           int64    `json:"last_used_at"`
	Note                 string   `json:"note"`
	CreatedAt            int64    `json:"created_at"`
	UpdatedAt            int64    `json:"updated_at"`
}

type Account struct {
	ID                  int64          `json:"id"`
	Name                string         `json:"name"`
	Phone               string         `json:"phone"`
	UserID              string         `json:"userid"`
	Nickname            string         `json:"nickname"`
	Password            string         `json:"-"` // decrypted in memory, AES-256-GCM encrypted in SQLite
	Session             string         `json:"-"` // decrypted in memory, AES-256-GCM encrypted in SQLite
	Enabled             bool           `json:"enabled"`
	GroupName           string         `json:"group_name"`
	Priority            int            `json:"priority"`
	ProxyURL            string         `json:"proxy_url"`
	ExpireAt            int64          `json:"expire_at"`
	ObtainedAt          int64          `json:"obtained_at"`
	Identity            loomy.Identity `json:"identity"`
	Balance             *int64         `json:"balance"`
	DailyBalance        *int64         `json:"daily_balance"`
	Available           *int64         `json:"available"`
	QuotaUpdatedAt      int64          `json:"quota_updated_at"`
	CooldownUntil       int64          `json:"cooldown_until"`
	LastUsedAt          int64          `json:"last_used_at"`
	RequestCount        int64          `json:"request_count"`
	PointsUsed          int64          `json:"points_used"`
	FailureCount        int64          `json:"failure_count"`
	ConsecutiveFailures int            `json:"consecutive_failures"`
	CircuitBroken       bool           `json:"circuit_broken"`
	LastError           string         `json:"last_error"`
	CreatedAt           int64          `json:"created_at"`
	UpdatedAt           int64          `json:"updated_at"`
}

func (a *Account) SessionValid() bool {
	if a.Session == "" {
		return false
	}
	return a.ExpireAt == 0 || a.ExpireAt > time.Now().Unix()
}

func (a *Account) InCooldown() bool {
	return a.CooldownUntil > time.Now().Unix()
}

func (a *Account) DaysLeft() *float64 {
	if a.ExpireAt <= 0 {
		return nil
	}
	d := float64(a.ExpireAt-time.Now().Unix()) / 86400.0
	return &d
}

type AccountPublicView struct {
	ID                  int64          `json:"id"`
	Name                string         `json:"name"`
	Phone               string         `json:"phone"`
	UserID              string         `json:"userid"`
	Nickname            string         `json:"nickname"`
	Enabled             bool           `json:"enabled"`
	GroupName           string         `json:"group_name"`
	Priority            int            `json:"priority"`
	ProxyURL            string         `json:"proxy_url"`
	HasPassword         bool           `json:"has_password"`
	SessionMasked       string         `json:"session_masked"`
	SessionValid        bool           `json:"session_valid"`
	SessionDaysLeft     *float64       `json:"session_days_left"`
	ExpireAt            int64          `json:"expire_at"`
	Balance             *int64         `json:"balance"`
	DailyBalance        *int64         `json:"daily_balance"`
	Available           *int64         `json:"available"`
	QuotaUpdatedAt      int64          `json:"quota_updated_at"`
	InCooldown          bool           `json:"in_cooldown"`
	CooldownSecondsLeft int64          `json:"cooldown_seconds_left"`
	RequestCount        int64          `json:"request_count"`
	PointsUsed          int64          `json:"points_used"`
	FailureCount        int64          `json:"failure_count"`
	ConsecutiveFailures int            `json:"consecutive_failures"`
	CircuitBroken       bool           `json:"circuit_broken"`
	LastError           string         `json:"last_error"`
	LastUsedAt          int64          `json:"last_used_at"`
	Identity            loomy.Identity `json:"identity"`
	CreatedAt           int64          `json:"created_at"`
}

func (a *Account) PublicView() AccountPublicView {
	masked := ""
	if len(a.Session) > 8 {
		masked = a.Session[:8] + "…"
	} else if a.Session != "" {
		masked = "••••"
	}
	now := time.Now().Unix()
	cdLeft := int64(0)
	if a.CooldownUntil > now {
		cdLeft = a.CooldownUntil - now
	}
	grp := a.GroupName
	if grp == "" {
		grp = "default"
	}
	return AccountPublicView{
		ID:                  a.ID,
		Name:                a.Name,
		Phone:               a.Phone,
		UserID:              a.UserID,
		Nickname:            a.Nickname,
		Enabled:             a.Enabled,
		GroupName:           grp,
		Priority:            a.Priority,
		ProxyURL:            a.ProxyURL,
		HasPassword:         a.Password != "",
		SessionMasked:       masked,
		SessionValid:        a.SessionValid(),
		SessionDaysLeft:     a.DaysLeft(),
		ExpireAt:            a.ExpireAt,
		Balance:             a.Balance,
		DailyBalance:        a.DailyBalance,
		Available:           a.Available,
		QuotaUpdatedAt:      a.QuotaUpdatedAt,
		InCooldown:          cdLeft > 0,
		CooldownSecondsLeft: cdLeft,
		RequestCount:        a.RequestCount,
		PointsUsed:          a.PointsUsed,
		FailureCount:        a.FailureCount,
		ConsecutiveFailures: a.ConsecutiveFailures,
		CircuitBroken:       a.CircuitBroken,
		LastError:           a.LastError,
		LastUsedAt:          a.LastUsedAt,
		Identity:            a.Identity,
		CreatedAt:           a.CreatedAt,
	}
}

type ModelMapping struct {
	ID          int64  `json:"id"`
	SourceModel string `json:"source_model"`
	TargetModel string `json:"target_model"`
	Enabled     bool   `json:"enabled"`
	Note        string `json:"note"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

type ModelPrompt struct {
	ID           int64  `json:"id"`
	ModelPattern string `json:"model_pattern"`
	SystemPrompt string `json:"system_prompt"`
	InjectMode   string `json:"inject_mode"` // prepend | append | replace
	Enabled      bool   `json:"enabled"`
	Note         string `json:"note"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
}

type RequestLog struct {
	ID               int64  `json:"id"`
	RequestID        string `json:"request_id"`
	CreatedAt        int64  `json:"created_at"`
	APIKeyID         *int64 `json:"api_key_id"`
	APIKeyName       string `json:"api_key_name"`
	AccountID        *int64 `json:"account_id"`
	AccountName      string `json:"account_name"`
	Dialect          string `json:"dialect"`
	RequestedModel   string `json:"requested_model"`
	Model            string `json:"model"`
	Stream           bool   `json:"stream"`
	StatusCode       int    `json:"status_code"`
	LatencyMs        int64  `json:"latency_ms"`
	TTFTMs           int64  `json:"ttft_ms"`
	RetryCount       int    `json:"retry_count"`
	PromptTokens     int64  `json:"prompt_tokens"`
	CompletionTokens int64  `json:"completion_tokens"`
	ReasoningTokens  int64  `json:"reasoning_tokens"`
	PointsConsumed   int64  `json:"points_consumed"`
	ClientIP         string `json:"client_ip"`
	ErrorMsg         string `json:"error_msg"`
}

type RuntimeSettings struct {
	Strategy                string `json:"strategy"`
	MaxRetries              int    `json:"max_retries"`
	CooldownSeconds         int    `json:"cooldown_seconds"`
	CircuitBreakerThreshold int    `json:"circuit_breaker_threshold"`
	SessionRenewBeforeDays  int    `json:"session_renew_before_days"`
	QuotaRefreshMinutes     int    `json:"quota_refresh_minutes"`
	DefaultModel            string `json:"default_model"`
	StripModelPrefix        bool   `json:"strip_model_prefix"`
	ExposeAliasModels       bool   `json:"expose_alias_models"`
	Upstream                string `json:"upstream"`
	AccountBase             string `json:"account_base"`
	AccountAppID            string `json:"account_appid"`
	LoomyVersion            string `json:"loomy_version"`
	IdentityMode            string `json:"identity_mode"`
	Proxy                   string `json:"proxy"`
	TimeoutSeconds          int    `json:"timeout_seconds"`
	LogRetentionDays        int    `json:"log_retention_days"`

	// Alerts
	AlertEnabled          bool   `json:"alert_enabled"`
	AlertWebhookURL       string `json:"alert_webhook_url"`
	AlertTelegramBotToken string `json:"alert_telegram_bot_token"`
	AlertTelegramChatID   string `json:"alert_telegram_chat_id"`
	AlertLowPoints        int64  `json:"alert_low_points"`
	AlertMinUsable        int    `json:"alert_min_usable"`
	AlertCooldownMinutes  int    `json:"alert_cooldown_minutes"`
}

func DefaultRuntimeSettings() RuntimeSettings {
	return RuntimeSettings{
		Strategy:                "balance",
		MaxRetries:              2,
		CooldownSeconds:         300,
		CircuitBreakerThreshold: 5,
		SessionRenewBeforeDays:  3,
		QuotaRefreshMinutes:     30,
		DefaultModel:            loomy.DefaultModel,
		StripModelPrefix:        true,
		ExposeAliasModels:       true,
		Upstream:                loomy.DefaultModelBase,
		AccountBase:             loomy.DefaultAccountBase,
		AccountAppID:            loomy.DefaultAccountAppID,
		LoomyVersion:            loomy.DefaultLoomyVersion,
		IdentityMode:            "per_account",
		Proxy:                   "",
		TimeoutSeconds:          1200,
		LogRetentionDays:        30,
		AlertEnabled:            false,
		AlertLowPoints:          5000,
		AlertMinUsable:          1,
		AlertCooldownMinutes:    30,
	}
}
