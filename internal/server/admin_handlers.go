package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"loomy-gateway/internal/db"
	"loomy-gateway/internal/loomy"
	"loomy-gateway/internal/pool"
	"loomy-gateway/internal/security"
)

func decodeJSONBody(r *http.Request, dst any) error {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return nil
	}
	return json.Unmarshal(raw, dst)
}

func (s *Server) setAdminCookie(w http.ResponseWriter, token string, expUnix int64) {
	maxAge := int(expUnix - time.Now().Unix())
	if maxAge < 0 {
		maxAge = 0
	}
	http.SetCookie(w, &http.Cookie{
		Name:     adminSessionCookie,
		Value:    token,
		Path:     s.cfg.AdminPath,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   maxAge,
	})
}

func (s *Server) clearAdminCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     adminSessionCookie,
		Value:    "",
		Path:     s.cfg.AdminPath,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
}

// --- Auth ---

func (s *Server) handleAdminLogin(w http.ResponseWriter, r *http.Request) {
	writeSecurityHeaders(w, true)
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	username := strings.TrimSpace(req.Username)
	password := req.Password
	ip := s.clientIP(r)
	limitKeys := []string{"ip:" + ip}
	if username != "" {
		limitKeys = append(limitKeys, "user:"+strings.ToLower(username))
	}

	if ok, retryAfter := s.limiter.Check(limitKeys...); !ok {
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"error":       fmt.Sprintf("登录失败次数过多，请 %d 秒后重试", retryAfter),
			"retry_after": retryAfter,
		})
		return
	}

	admin, err := s.store.GetAdminByUsername(username)
	if err != nil || admin == nil || !security.VerifyPassword(admin.PasswordHash, password) {
		rem, lockedSec := s.limiter.RecordFailure(limitKeys...)
		if lockedSec > 0 {
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error":       fmt.Sprintf("连续登录失败已触发保护锁定，请 %d 分钟后重试", (lockedSec+59)/60),
				"retry_after": lockedSec,
			})
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error":     fmt.Sprintf("用户名或密码错误（剩余尝试 %d 次）", rem),
			"remaining": rem,
		})
		return
	}

	s.limiter.Reset(limitKeys...)
	ttl := time.Duration(s.cfg.SessionTTLHour) * time.Hour
	token, exp, err := s.store.CreateAdminSession(admin.ID, ip, r.UserAgent(), ttl)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "创建会话失败"})
		return
	}
	_ = s.store.RecordAdminLogin(admin.ID, ip)
	s.setAdminCookie(w, token, exp)

	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"admin": map[string]any{
			"id":            admin.ID,
			"username":      admin.Username,
			"last_login_at": admin.LastLoginAt,
			"last_login_ip": admin.LastLoginIP,
		},
	})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	writeSecurityHeaders(w, true)
	if c, err := r.Cookie(adminSessionCookie); err == nil && c.Value != "" {
		_ = s.store.DeleteAdminSession(c.Value)
	}
	s.clearAdminCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	admin := adminFromCtx(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"admin": map[string]any{
			"id":            admin.ID,
			"username":      admin.Username,
			"last_login_at": admin.LastLoginAt,
			"last_login_ip": admin.LastLoginIP,
		},
		"admin_path": s.cfg.AdminPath,
	})
}

func (s *Server) handleAdminUpdatePassword(w http.ResponseWriter, r *http.Request) {
	admin := adminFromCtx(r.Context())
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewUsername     string `json:"new_username"`
		NewPassword     string `json:"new_password"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	if !security.VerifyPassword(admin.PasswordHash, req.CurrentPassword) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "当前密码不正确"})
		return
	}
	if req.NewPassword != "" && len(req.NewPassword) < 8 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "新密码长度不能少于 8 位"})
		return
	}
	if strings.TrimSpace(req.NewUsername) == "" && req.NewPassword == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请填写要修改的新用户名或新密码"})
		return
	}
	if err := s.store.UpdateAdminCredentials(admin.ID, req.NewUsername, req.NewPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "修改失败: " + err.Error()})
		return
	}
	if req.NewPassword != "" {
		ttl := time.Duration(s.cfg.SessionTTLHour) * time.Hour
		token, exp, err := s.store.CreateAdminSession(admin.ID, s.clientIP(r), r.UserAgent(), ttl)
		if err == nil {
			s.setAdminCookie(w, token, exp)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --- Dashboard & Models ---

func (s *Server) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	_, poolSum := s.pool.PublicSnapshot()
	keys, _ := s.store.ListAPIKeys()
	activeKeys := 0
	for _, k := range keys {
		if k.Enabled {
			activeKeys++
		}
	}
	stats, _ := s.store.GetDashboardStats()
	models := s.pool.Catalogue()
	mappings, _ := s.store.ListModelMappings()
	prompts, _ := s.store.ListModelPrompts()
	activePrompts := 0
	for _, p := range prompts {
		if p.Enabled {
			activePrompts++
		}
	}
	st := s.pool.Settings()

	writeJSON(w, http.StatusOK, map[string]any{
		"pool": poolSum,
		"keys": map[string]any{
			"total":  len(keys),
			"active": activeKeys,
		},
		"models_count":   len(models),
		"mappings_count": len(mappings),
		"prompts_count":  activePrompts,
		"models":         models,
		"stats":          stats,
		"settings":       st,
	})
}

func (s *Server) handleAdminRefreshModels(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := parseCtxTimeout(r.Context(), 30)
	defer cancel()
	if err := s.pool.RefreshModels(ctx); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error(), "models": s.pool.Catalogue()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "models": s.pool.Catalogue()})
}

// --- Model Mappings ---

func (s *Server) handleAdminListMappings(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListModelMappings()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mappings": list, "models": s.pool.Catalogue()})
}

func (s *Server) handleAdminUpsertMapping(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SourceModel string `json:"source_model"`
		TargetModel string `json:"target_model"`
		Enabled     *bool  `json:"enabled"`
		Note        string `json:"note"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	en := true
	if req.Enabled != nil {
		en = *req.Enabled
	}
	m, err := s.store.UpsertModelMapping(req.SourceModel, req.TargetModel, req.Note, en)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	_ = s.pool.ReloadModelMappings()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mapping": m})
}

func (s *Server) handleAdminMappingPresets(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Preset string `json:"preset"`
	}
	_ = decodeJSONBody(r, &req)

	type pair struct{ src, dst, note string }
	var pairs []pair
	switch req.Preset {
	case "claude":
		pairs = []pair{
			{"claude-opus-4-5", "qwen-3.8-max", "Claude Opus 映射"},
			{"claude-sonnet-4-5", "Kimi-k2.6", "Claude Sonnet 映射"},
			{"claude-3-7-sonnet-20250219", "Kimi-k2.6", "Claude 3.7 Sonnet 映射"},
			{"claude-3-5-sonnet-20241022", "deepseek-v4-flash-0731", "Claude 3.5 Sonnet 映射"},
			{"claude-haiku-4-5", "spark-x", "Claude Haiku 低倍率映射"},
			{"claude-3-5-haiku-20241022", "spark-x", "Claude 3.5 Haiku 映射"},
		}
	case "openai":
		pairs = []pair{
			{"gpt-4o", "Kimi-k2.6", "GPT-4o 映射"},
			{"gpt-4o-mini", "GLM-5.3-Flash", "GPT-4o-mini 低倍率映射"},
			{"gpt-4.1", "qwen-3.8-max", "GPT-4.1 映射"},
			{"gpt-5", "qwen-3.8-max", "GPT-5 映射"},
			{"o3-mini", "deepseek-v4-flash-0731", "O3-mini 推理映射"},
		}
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "未知预设: " + req.Preset})
		return
	}
	applied := 0
	for _, p := range pairs {
		if _, err := s.store.UpsertModelMapping(p.src, p.dst, p.note, true); err == nil {
			applied++
		}
	}
	_ = s.pool.ReloadModelMappings()
	list, _ := s.store.ListModelMappings()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "applied": applied, "mappings": list})
}

func (s *Server) handleAdminMappingItem(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodPatch:
		var req struct {
			SourceModel *string `json:"source_model"`
			TargetModel *string `json:"target_model"`
			Enabled     *bool   `json:"enabled"`
			Note        *string `json:"note"`
		}
		if err := decodeJSONBody(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
			return
		}
		m, err := s.store.UpdateModelMapping(id, req.SourceModel, req.TargetModel, req.Note, req.Enabled)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		_ = s.pool.ReloadModelMappings()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "mapping": m})
	case http.MethodDelete:
		if err := s.store.DeleteModelMapping(id); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		_ = s.pool.ReloadModelMappings()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "方法不允许"})
	}
}

// --- Model Prompts ---

func (s *Server) handleAdminListPrompts(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListModelPrompts()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"prompts": list,
		"models":  s.pool.Catalogue(),
	})
}

func (s *Server) handleAdminUpsertPrompt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ModelPattern string `json:"model_pattern"`
		SystemPrompt string `json:"system_prompt"`
		InjectMode   string `json:"inject_mode"`
		Enabled      *bool  `json:"enabled"`
		Note         string `json:"note"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	en := true
	if req.Enabled != nil {
		en = *req.Enabled
	}
	p, err := s.store.UpsertModelPrompt(req.ModelPattern, req.SystemPrompt, req.InjectMode, req.Note, en)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	_ = s.pool.ReloadModelPrompts()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "prompt": p})
}

func (s *Server) handleAdminPromptPreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model string `json:"model"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	requested := strings.TrimSpace(req.Model)
	actual, mapped := s.pool.ResolveModel(requested)
	matched := s.pool.MatchModelPrompt(requested, actual)
	writeJSON(w, http.StatusOK, map[string]any{
		"requested_model": requested,
		"actual_model":    actual,
		"mapped":          mapped,
		"matched":         matched,
	})
}

func (s *Server) handleAdminPromptItem(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodPatch:
		var req struct {
			ModelPattern *string `json:"model_pattern"`
			SystemPrompt *string `json:"system_prompt"`
			InjectMode   *string `json:"inject_mode"`
			Enabled      *bool   `json:"enabled"`
			Note         *string `json:"note"`
		}
		if err := decodeJSONBody(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
			return
		}
		p, err := s.store.UpdateModelPrompt(id, req.ModelPattern, req.SystemPrompt, req.InjectMode, req.Note, req.Enabled)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		_ = s.pool.ReloadModelPrompts()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "prompt": p})
	case http.MethodDelete:
		if err := s.store.DeleteModelPrompt(id); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		_ = s.pool.ReloadModelPrompts()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "方法不允许"})
	}
}

// --- Accounts ---

func (s *Server) handleAdminListAccounts(w http.ResponseWriter, r *http.Request) {
	accs, sum := s.pool.PublicSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts":     accs,
		"summary":      sum,
		"total":        sum.TotalAccounts,
		"usable":       sum.UsableAccounts,
		"total_points": sum.TotalAvailable,
		"strategy":     sum.Strategy,
	})
}

func (s *Server) handleAdminAddAccount(w http.ResponseWriter, r *http.Request) {
	var req pool.AddAccountRequest
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	ctx, cancel := parseCtxTimeout(r.Context(), 35)
	defer cancel()
	acc, err := s.pool.AddAccount(ctx, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "account": acc.PublicView()})
}

func (s *Server) handleAdminImportAccounts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Items      []json.RawMessage `json:"items"`
		GroupName  string            `json:"group_name"`
		Overwrite  bool              `json:"overwrite"`
		CheckQuota bool              `json:"check_quota"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "JSON 格式解析失败: " + err.Error()})
		return
	}
	if len(req.Items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "导入内容为空"})
		return
	}
	ctx, cancel := parseCtxTimeout(r.Context(), 90)
	defer cancel()
	result := s.pool.BatchImportJSON(ctx, req.Items, req.GroupName, req.Overwrite, req.CheckQuota)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": result})
}

func (s *Server) handleAdminBatchAccounts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs       []int64 `json:"ids"`
		Action    string  `json:"action"`
		GroupName string  `json:"group_name"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	ctx, cancel := parseCtxTimeout(r.Context(), 90)
	defer cancel()
	affected, err := s.pool.BatchAccountAction(ctx, req.IDs, req.Action, req.GroupName)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "affected": affected})
}

func (s *Server) handleAdminSendSMS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := decodeJSONBody(r, &req); err != nil || strings.TrimSpace(req.Phone) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请填写手机号"})
		return
	}
	ctx, cancel := parseCtxTimeout(r.Context(), 25)
	defer cancel()
	ident := loomy.NewIdentity(s.pool.Settings().IdentityMode)
	msgid, err := s.pool.AccountClient().SendSMSCode(ctx, strings.TrimSpace(req.Phone), ident)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "msgid": msgid, "identity": ident})
}

func (s *Server) handleAdminVerifySMS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string          `json:"name"`
		Phone     string          `json:"phone"`
		Code      string          `json:"code"`
		MsgID     string          `json:"msgid"`
		GroupName string          `json:"group_name"`
		Identity  *loomy.Identity `json:"identity"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	if strings.TrimSpace(req.Phone) == "" || strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.MsgID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "手机号、验证码和 msgid 均不能为空"})
		return
	}
	ident := loomy.NewIdentity(s.pool.Settings().IdentityMode)
	if req.Identity != nil && !req.Identity.IsEmpty() {
		ident = *req.Identity
	}
	ctx, cancel := parseCtxTimeout(r.Context(), 30)
	defer cancel()
	res, err := s.pool.AccountClient().LoginBySMS(ctx, strings.TrimSpace(req.Phone), strings.TrimSpace(req.Code), strings.TrimSpace(req.MsgID), ident)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	acc, err := s.pool.AddAccount(ctx, pool.AddAccountRequest{
		Name:       req.Name,
		Phone:      strings.TrimSpace(req.Phone),
		Session:    res.Session,
		UserID:     res.UserID,
		GroupName:  req.GroupName,
		Identity:   &ident,
		CheckQuota: true,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "account": acc.PublicView()})
}

func (s *Server) handleAdminRefreshAllQuotas(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := parseCtxTimeout(r.Context(), 90)
	defer cancel()
	okCount, failCount := s.pool.RefreshAllQuotas(ctx)
	accs, sum := s.pool.PublicSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"refreshed":    okCount,
		"failed":       failCount,
		"accounts":     accs,
		"summary":      sum,
		"usable":       sum.UsableAccounts,
		"total_points": sum.TotalAvailable,
	})
}

func (s *Server) handleAdminAccountAction(w http.ResponseWriter, r *http.Request, id int64, action string) {
	ctx, cancel := parseCtxTimeout(r.Context(), 35)
	defer cancel()

	switch {
	case action == "" && r.Method == http.MethodPatch:
		var req pool.UpdateAccountRequest
		if err := decodeJSONBody(r, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
			return
		}
		acc, err := s.pool.UpdateAccount(id, req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "account": acc.PublicView()})

	case action == "" && r.Method == http.MethodDelete:
		if err := s.pool.DeleteAccount(id); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})

	case action == "renew" && r.Method == http.MethodPost:
		acc, err := s.pool.EnsureSession(ctx, id, true)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if qAcc, err := s.pool.RefreshQuota(ctx, id); err == nil {
			acc = qAcc
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "account": acc.PublicView()})

	case action == "quota" && r.Method == http.MethodPost:
		acc, err := s.pool.RefreshQuota(ctx, id)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "account": acc.PublicView()})

	case action == "records" && r.Method == http.MethodGet:
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 || limit > 50 {
			limit = 30
		}
		ledger, err := s.pool.GetAccountPointsRecords(ctx, id, limit)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ledger": ledger})

	case action == "rebind" && r.Method == http.MethodPost:
		acc, err := s.pool.RebindIdentity(ctx, id)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "account": acc.PublicView()})

	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知操作"})
	}
}

// --- API Keys ---

func (s *Server) handleAdminListKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := s.store.ListAPIKeys()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	_, sum := s.pool.PublicSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{"keys": keys, "groups": sum.Groups})
}

func (s *Server) handleAdminCreateKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name          string   `json:"name"`
		AllowedModels []string `json:"allowed_models"`
		PointsLimit   *int64   `json:"points_limit"`
		RPMLimit      int      `json:"rpm_limit"`
		IPWhitelist   string   `json:"ip_whitelist"`
		AccountGroup  string   `json:"account_group"`
		ExpiresAt     *int64   `json:"expires_at"`
		Note          string   `json:"note"`
	}
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "请求格式无效"})
		return
	}
	if req.PointsLimit != nil && *req.PointsLimit <= 0 {
		req.PointsLimit = nil
	}
	if req.ExpiresAt != nil && *req.ExpiresAt <= 0 {
		req.ExpiresAt = nil
	}
	key, plainKey, err := s.store.CreateAPIKey(db.CreateAPIKeyInput{
		Name:          req.Name,
		AllowedModels: req.AllowedModels,
		PointsLimit:   req.PointsLimit,
		RPMLimit:      req.RPMLimit,
		IPWhitelist:   req.IPWhitelist,
		AccountGroup:  req.AccountGroup,
		ExpiresAt:     req.ExpiresAt,
		Note:          req.Note,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"key":       key,
		"plain_key": plainKey,
	})
}

func (s *Server) handleAdminKeyItem(w http.ResponseWriter, r *http.Request, id int64, action string) {
	if action == "rotate" && r.Method == http.MethodPost {
		key, plainKey, err := s.store.RotateAPIKey(id)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": key, "plain_key": plainKey})
		return
	}
	if action != "" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知操作"})
		return
	}

	switch r.Method {
	case http.MethodPatch:
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "读取请求失败"})
			return
		}
		var rawMap map[string]json.RawMessage
		if err := json.Unmarshal(raw, &rawMap); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "JSON 格式无效"})
			return
		}
		var in db.UpdateAPIKeyInput
		if v, ok := rawMap["name"]; ok {
			var sVal string
			if json.Unmarshal(v, &sVal) == nil {
				in.Name = &sVal
			}
		}
		if v, ok := rawMap["enabled"]; ok {
			var bVal bool
			if json.Unmarshal(v, &bVal) == nil {
				in.Enabled = &bVal
			}
		}
		if v, ok := rawMap["allowed_models"]; ok {
			var arr []string
			if json.Unmarshal(v, &arr) == nil {
				in.AllowedModels = &arr
			}
		}
		if v, ok := rawMap["points_limit"]; ok {
			var pVal *int64
			if string(v) != "null" {
				var n int64
				if json.Unmarshal(v, &n) == nil && n > 0 {
					pVal = &n
				}
			}
			in.PointsLimit = &pVal
		}
		if v, ok := rawMap["rpm_limit"]; ok {
			var n int
			if json.Unmarshal(v, &n) == nil {
				in.RPMLimit = &n
			}
		}
		if v, ok := rawMap["ip_whitelist"]; ok {
			var sVal string
			if json.Unmarshal(v, &sVal) == nil {
				in.IPWhitelist = &sVal
			}
		}
		if v, ok := rawMap["account_group"]; ok {
			var sVal string
			if json.Unmarshal(v, &sVal) == nil {
				in.AccountGroup = &sVal
			}
		}
		if v, ok := rawMap["expires_at"]; ok {
			var eVal *int64
			if string(v) != "null" {
				var n int64
				if json.Unmarshal(v, &n) == nil && n > 0 {
					eVal = &n
				}
			}
			in.ExpiresAt = &eVal
		}
		if v, ok := rawMap["note"]; ok {
			var sVal string
			if json.Unmarshal(v, &sVal) == nil {
				in.Note = &sVal
			}
		}
		if v, ok := rawMap["reset_usage"]; ok {
			var bVal bool
			if json.Unmarshal(v, &bVal) == nil {
				in.ResetUsage = bVal
			}
		}
		updated, err := s.store.UpdateAPIKey(id, in)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": updated})

	case http.MethodDelete:
		if err := s.store.DeleteAPIKey(id); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "方法不允许"})
	}
}

// --- Logs ---

func parseLogQuery(r *http.Request) db.LogQuery {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	pageSize, _ := strconv.Atoi(q.Get("page_size"))
	keyID, _ := strconv.ParseInt(q.Get("api_key_id"), 10, 64)
	return db.LogQuery{
		Page:        page,
		PageSize:    pageSize,
		Model:       q.Get("model"),
		APIKeyID:    keyID,
		AccountName: q.Get("account_name"),
		Dialect:     q.Get("dialect"),
		StatusClass: q.Get("status"),
		Keyword:     q.Get("q"),
	}
}

func (s *Server) handleAdminLogs(w http.ResponseWriter, r *http.Request) {
	res, err := s.store.QueryRequestLogs(parseLogQuery(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleAdminExportLogsCSV(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.ExportRequestLogs(parseLogQuery(r), 5000)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	filename := fmt.Sprintf("loomy-logs-%s.csv", time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.WriteHeader(http.StatusOK)
	// UTF-8 BOM for Excel compatibility
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"ID", "RequestID", "Time", "Dialect", "RequestedModel", "ActualModel", "Stream",
		"StatusCode", "LatencyMs", "TTFTMs", "Retries", "PromptTokens", "CompletionTokens",
		"ReasoningTokens", "PointsConsumed", "APIKey", "Account", "ClientIP", "Error",
	})
	for _, row := range rows {
		_ = cw.Write([]string{
			strconv.FormatInt(row.ID, 10),
			row.RequestID,
			time.Unix(row.CreatedAt, 0).Format("2006-01-02 15:04:05"),
			row.Dialect,
			row.RequestedModel,
			row.Model,
			strconv.FormatBool(row.Stream),
			strconv.Itoa(row.StatusCode),
			strconv.FormatInt(row.LatencyMs, 10),
			strconv.FormatInt(row.TTFTMs, 10),
			strconv.Itoa(row.RetryCount),
			strconv.FormatInt(row.PromptTokens, 10),
			strconv.FormatInt(row.CompletionTokens, 10),
			strconv.FormatInt(row.ReasoningTokens, 10),
			strconv.FormatInt(row.PointsConsumed, 10),
			row.APIKeyName,
			row.AccountName,
			row.ClientIP,
			row.ErrorMsg,
		})
	}
	cw.Flush()
}

func (s *Server) handleAdminClearLogs(w http.ResponseWriter, r *http.Request) {
	deleted, err := s.store.ClearAllLogs()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": deleted})
}

// --- Playground ---

func (s *Server) handleAdminPlaygroundChat(w http.ResponseWriter, r *http.Request) {
	s.executeOpenAIChat(w, r, nil, "playground")
}

// --- Settings & Alerts ---

func (s *Server) handleAdminGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"settings":   s.pool.Settings(),
		"admin_path": s.cfg.AdminPath,
	})
}

func (s *Server) handleAdminSaveSettings(w http.ResponseWriter, r *http.Request) {
	req := s.pool.Settings()
	if err := decodeJSONBody(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "配置格式无效"})
		return
	}
	saved, err := s.pool.UpdateSettings(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": saved})
}

func (s *Server) handleAdminTestAlert(w http.ResponseWriter, r *http.Request) {
	st := s.pool.Settings()
	_ = decodeJSONBody(r, &st)
	ctx, cancel := parseCtxTimeout(r.Context(), 15)
	defer cancel()
	if err := s.pool.Alerter().SendTest(ctx, st); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
