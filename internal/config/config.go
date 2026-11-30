package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config holds bootstrap runtime configuration loaded from config.json + env overrides.
// Dynamic operational settings (routing strategy, retries, cooldown, proxy, etc.) live in SQLite.
type Config struct {
	Host           string `json:"host"`
	Port           int    `json:"port"`
	DataDir        string `json:"data_dir"`
	AdminPath      string `json:"admin_path"`
	MasterKeyHex   string `json:"master_key_hex"`
	CookieSecure   bool   `json:"cookie_secure"`
	TrustProxy     bool   `json:"trust_proxy"`
	SessionTTLHour int    `json:"session_ttl_hours"`
	InitAdminUser  string `json:"-"`
	InitAdminPass  string `json:"-"`
	ConfigFilePath string `json:"-"`
}

func randomHex(nBytes int) (string, error) {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// NormalizeAdminPath ensures AdminPath starts with "/" and has no trailing slash.
func NormalizeAdminPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	p = strings.TrimRight(p, "/")
	if p == "" || p == "/" {
		return ""
	}
	return p
}

// LoadOrInit loads config.json or initializes a hardened default config with 0600 permissions.
func LoadOrInit(configPath string) (*Config, bool, error) {
	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return nil, false, err
	}

	cfg := &Config{
		Host:           "127.0.0.1",
		Port:           17890,
		DataDir:        filepath.Join(filepath.Dir(absPath), "data"),
		CookieSecure:   true,
		TrustProxy:     true,
		SessionTTLHour: 24 * 7,
		ConfigFilePath: absPath,
	}

	created := false
	raw, err := os.ReadFile(absPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, false, fmt.Errorf("read config %s: %w", absPath, err)
		}
		created = true
	} else if len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, cfg); err != nil {
			return nil, false, fmt.Errorf("parse config %s: %w", absPath, err)
		}
	}

	changed := created
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
		changed = true
	}
	if cfg.Port <= 0 {
		cfg.Port = 17890
		changed = true
	}
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(filepath.Dir(absPath), "data")
		changed = true
	}
	if cfg.SessionTTLHour <= 0 {
		cfg.SessionTTLHour = 24 * 7
		changed = true
	}
	cfg.AdminPath = NormalizeAdminPath(cfg.AdminPath)
	if cfg.AdminPath == "" {
		suffix, err := randomHex(5)
		if err != nil {
			return nil, false, err
		}
		cfg.AdminPath = "/console-" + suffix
		changed = true
	}
	if len(cfg.MasterKeyHex) != 64 {
		mk, err := randomHex(32)
		if err != nil {
			return nil, false, err
		}
		cfg.MasterKeyHex = mk
		changed = true
	} else if _, err := hex.DecodeString(cfg.MasterKeyHex); err != nil {
		return nil, false, fmt.Errorf("invalid master_key_hex in %s: %w", absPath, err)
	}

	// Environment overrides (never written back unless config was newly created)
	if v := strings.TrimSpace(os.Getenv("LOOMY_HOST")); v != "" {
		cfg.Host = v
	}
	if v := strings.TrimSpace(os.Getenv("LOOMY_DATA_DIR")); v != "" {
		cfg.DataDir = v
	}
	if v := strings.TrimSpace(os.Getenv("LOOMY_ADMIN_PATH")); v != "" {
		if norm := NormalizeAdminPath(v); norm != "" {
			cfg.AdminPath = norm
		}
	}
	if v := strings.TrimSpace(os.Getenv("LOOMY_COOKIE_SECURE")); v != "" {
		cfg.CookieSecure = strings.EqualFold(v, "true") || v == "1"
	}
	cfg.InitAdminUser = strings.TrimSpace(os.Getenv("LOOMY_ADMIN_USER"))
	cfg.InitAdminPass = strings.TrimSpace(os.Getenv("LOOMY_ADMIN_PASS"))

	if err := os.MkdirAll(filepath.Dir(absPath), 0o750); err != nil {
		return nil, false, err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return nil, false, err
	}

	if changed {
		if err := cfg.Save(); err != nil {
			return nil, false, err
		}
	}
	return cfg, created, nil
}

// Save writes config atomically with 0600 permissions.
func (c *Config) Save() error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := c.ConfigFilePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.ConfigFilePath)
}

func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "loomy-gateway.db")
}

func (c *Config) MasterKey() ([]byte, error) {
	b, err := hex.DecodeString(c.MasterKeyHex)
	if err != nil || len(b) != 32 {
		return nil, fmt.Errorf("master key must be 32 bytes (64 hex chars)")
	}
	return b, nil
}
