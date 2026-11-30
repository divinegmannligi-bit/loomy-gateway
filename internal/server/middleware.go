package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"loomy-gateway/internal/db"
)

type ctxKey int

const (
	ctxKeyAdmin ctxKey = iota + 1
	ctxKeyAPIKey
)

const adminSessionCookie = "lm_admin_sid"

func adminFromCtx(ctx context.Context) *db.Admin {
	v, _ := ctx.Value(ctxKeyAdmin).(*db.Admin)
	return v
}

func apiKeyFromCtx(ctx context.Context) *db.APIKey {
	v, _ := ctx.Value(ctxKeyAPIKey).(*db.APIKey)
	return v
}

func (s *Server) clientIP(r *http.Request) string {
	if s.cfg.TrustProxy {
		if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
			return cf
		}
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
				return strings.TrimSpace(parts[0])
			}
		}
		if xr := strings.TrimSpace(r.Header.Get("X-Real-IP")); xr != "" {
			return xr
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func writeSecurityHeaders(w http.ResponseWriter, isAdmin bool) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if isAdmin {
		w.Header().Set("Cache-Control", "no-store")
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	b, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

func writeOpenAIError(w http.ResponseWriter, status int, message, errType string) {
	if errType == "" {
		errType = "invalid_request_error"
	}
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"message": message,
			"type":    errType,
			"code":    status,
		},
	})
}

func writeAnthropicError(w http.ResponseWriter, status int, message, errType string) {
	if errType == "" {
		errType = "api_error"
	}
	writeJSON(w, status, map[string]any{
		"type": "error",
		"error": map[string]any{
			"type":    errType,
			"message": message,
		},
	})
}

func extractPresentedAPIKey(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if auth != "" {
		lower := strings.ToLower(auth)
		if strings.HasPrefix(lower, "bearer ") {
			return strings.TrimSpace(auth[7:])
		}
		if strings.HasPrefix(lower, "token ") {
			return strings.TrimSpace(auth[6:])
		}
		return auth
	}
	for _, h := range []string{"x-api-key", "api-key", "apikey"} {
		if v := strings.TrimSpace(r.Header.Get(h)); v != "" {
			return v
		}
	}
	return ""
}

// requireAPIKey enforces strictly isolated API-key auth + IP whitelist + RPM rate limit + quota/expiry checks.
func (s *Server) requireAPIKey(anthropicErr bool, checkRPM bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeSecurityHeaders(w, false)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		fail := func(status int, msg, oaiType, anthType string) {
			if anthropicErr {
				writeAnthropicError(w, status, msg, anthType)
			} else {
				writeOpenAIError(w, status, msg, oaiType)
			}
		}

		rawKey := extractPresentedAPIKey(r)
		if rawKey == "" {
			fail(http.StatusUnauthorized, "缺少 API Key", "authentication_error", "authentication_error")
			return
		}

		key, err := s.store.LookupAPIKeyBySecret(rawKey)
		if err != nil || key == nil {
			fail(http.StatusUnauthorized, "无效的 API Key", "authentication_error", "authentication_error")
			return
		}
		if !key.Enabled {
			fail(http.StatusForbidden, "该 API Key 已被禁用", "permission_error", "permission_error")
			return
		}
		if key.ExpiresAt != nil && *key.ExpiresAt > 0 && *key.ExpiresAt <= time.Now().Unix() {
			fail(http.StatusForbidden, "该 API Key 已过期", "permission_error", "permission_error")
			return
		}
		ip := s.clientIP(r)
		if !key.AllowsIP(ip) {
			fail(http.StatusForbidden, fmt.Sprintf("来源 IP (%s) 不在该 API Key 白名单内", ip), "permission_error", "permission_error")
			return
		}
		if key.PointsLimit != nil && *key.PointsLimit > 0 && key.PointsUsed >= *key.PointsLimit {
			fail(http.StatusPaymentRequired, "该 API Key 积分额度已用尽", "insufficient_quota", "rate_limit_error")
			return
		}
		if checkRPM && key.RPMLimit > 0 {
			if ok, retryAfter := s.rpm.Allow(key.ID, key.RPMLimit); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				fail(http.StatusTooManyRequests, fmt.Sprintf("超过该 API Key 的速率限制 (%d RPM)，请 %d 秒后重试", key.RPMLimit, retryAfter), "rate_limit_error", "rate_limit_error")
				return
			}
		}

		ctx := context.WithValue(r.Context(), ctxKeyAPIKey, key)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeSecurityHeaders(w, true)
		c, err := r.Cookie(adminSessionCookie)
		if err != nil || strings.TrimSpace(c.Value) == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "未登录或会话已过期"})
			return
		}
		admin, _, err := s.store.ValidateAdminSession(c.Value)
		if err != nil || admin == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "会话无效，请重新登录"})
			return
		}
		ctx := context.WithValue(r.Context(), ctxKeyAdmin, admin)
		next(w, r.WithContext(ctx))
	}
}
