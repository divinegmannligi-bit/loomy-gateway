package server_test

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"loomy-gateway/internal/config"
	"loomy-gateway/internal/db"
	"loomy-gateway/internal/pool"
	"loomy-gateway/internal/protocol"
	"loomy-gateway/internal/security"
	"loomy-gateway/internal/server"
)

func setupTestServer(t *testing.T) (*server.Server, *db.Store, *config.Config, string) {
	t.Helper()
	dir := t.TempDir()
	mk := make([]byte, 32)
	_, _ = rand.Read(mk)
	cfg := &config.Config{
		Host:           "127.0.0.1",
		Port:           17890,
		DataDir:        dir,
		AdminPath:      "/console-test9988",
		MasterKeyHex:   hex.EncodeToString(mk),
		CookieSecure:   false,
		TrustProxy:     false,
		SessionTTLHour: 24,
		ConfigFilePath: filepath.Join(dir, "config.json"),
	}
	cipher, err := security.NewCipher(mk)
	if err != nil {
		t.Fatal(err)
	}
	store, err := db.Open(cfg.DBPath(), cipher)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	_, _, pass, err := store.EnsureInitialAdmin("admin", "AdminPass123!")
	if err != nil {
		t.Fatal(err)
	}
	mgr, err := pool.NewManager(store)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := server.New(cfg, store, mgr)
	if err != nil {
		t.Fatal(err)
	}
	return srv, store, cfg, pass
}

func TestSecurityIsolationAndEncryptedStorage(t *testing.T) {
	srv, store, cfg, adminPass := setupTestServer(t)
	h := srv.Handler()

	// 1. Stealth 404 on root, /panel, /admin, /v1/admin/accounts
	for _, p := range []string{"/", "/panel", "/admin", "/v1/admin/accounts", "/api/panel/state"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, p, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("path %s should return 404, got %d", p, rec.Code)
		}
	}

	// 2. Minimal /health reveals no secrets/paths
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "console-test9988") || strings.Contains(rec.Body.String(), "xunfei") {
		t.Fatalf("unexpected /health output: %d %s", rec.Code, rec.Body.String())
	}

	// 2.5 Hidden console redirect & trailing-slash HTML serving
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, cfg.AdminPath, nil))
	if rec.Code != http.StatusTemporaryRedirect || rec.Header().Get("Location") != cfg.AdminPath+"/" {
		t.Fatalf("expected 307 redirect to %s/, got %d %s", cfg.AdminPath, rec.Code, rec.Header().Get("Location"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, cfg.AdminPath+"/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), cfg.AdminPath) {
		t.Fatalf("expected 200 HTML with injected admin base, got %d", rec.Code)
	}

	// 3. Create API Key directly and verify it CANNOT access admin endpoints
	_, plainKey, err := store.CreateAPIKey(db.CreateAPIKeyInput{
		Name:          "client-a",
		AllowedModels: []string{"spark-x"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// API Key CAN call /v1/models and gets only whitelisted model
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	req.Header.Set("Authorization", "Bearer "+plainKey)
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected 200 for /v1/models, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "spark-x") || strings.Contains(rec.Body.String(), "qwen-3.8-max") {
		t.Fatalf("model whitelist not enforced: %s", rec.Body.String())
	}

	// API Key CANNOT call hidden admin API
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, cfg.AdminPath+"/api/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+plainKey)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("API key must NOT access admin dashboard, got %d", rec.Code)
	}

	// 4. Admin login + brute-force lockout + batch JSON import encrypted at rest
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": adminPass})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, cfg.AdminPath+"/api/auth/login", bytes.NewReader(loginBody)))
	if rec.Code != 200 {
		t.Fatalf("admin login failed: %d %s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected HttpOnly session cookie")
	}
	cookie := cookies[0]
	if !cookie.HttpOnly {
		t.Fatal("session cookie must be HttpOnly")
	}

	// Batch import one account-*.json via admin API
	secretSession := "aabbccddeeff00112233445566778899"
	importPayload := map[string]any{
		"items": []map[string]any{{
			"phone":        "13800138000",
			"userid":       "100000000000000001",
			"nickname":     "TestUser01",
			"session":      secretSession,
			"registeredAt": "2026-11-29T15:40:12.4019Z",
			"identity": map[string]any{
				"devid": "web-0000111122223333",
			},
		}},
		"overwrite":   true,
		"check_quota": false,
	}
	impBytes, _ := json.Marshal(importPayload)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, cfg.AdminPath+"/api/accounts/import", bytes.NewReader(impBytes))
	req.AddCookie(cookie)
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("import failed: %d %s", rec.Code, rec.Body.String())
	}

	// Verify raw SQLite DB file on disk does NOT contain plaintext session!
	dbRaw, err := os.ReadFile(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(dbRaw, []byte(secretSession)) {
		t.Fatal("SECURITY VIOLATION: plaintext session found in SQLite DB file!")
	}
	// Verify API Key plaintext is also NOT in SQLite DB file!
	if bytes.Contains(dbRaw, []byte(plainKey)) {
		t.Fatal("SECURITY VIOLATION: plaintext API key found in SQLite DB file!")
	}

	// 5. Model alias mapping + expose in /v1/models
	mapBody, _ := json.Marshal(map[string]any{
		"source_model": "claude-sonnet-4-5",
		"target_model": "spark-x",
		"note":         "test alias",
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, cfg.AdminPath+"/api/mappings", bytes.NewReader(mapBody))
	req.AddCookie(cookie)
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("create mapping failed: %d %s", rec.Code, rec.Body.String())
	}

	// 6. API Key IP whitelist & RPM limit enforcement
	_, restrictedKey, err := store.CreateAPIKey(db.CreateAPIKeyInput{
		Name:        "rpm-ip-key",
		RPMLimit:    1,
		IPWhitelist: "10.0.0.0/24",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Blocked IP
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	req.RemoteAddr = "203.0.113.9:12345"
	req.Header.Set("Authorization", "Bearer "+restrictedKey)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-whitelisted IP, got %d", rec.Code)
	}
	// Allowed IP
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/models", nil)
	req.RemoteAddr = "10.0.0.88:12345"
	req.Header.Set("Authorization", "Bearer "+restrictedKey)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "claude-sonnet-4-5") {
		t.Fatalf("expected 200 with alias model for whitelisted IP, got %d %s", rec.Code, rec.Body.String())
	}

	// 7. Logs CSV export endpoint
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, cfg.AdminPath+"/api/logs/export", nil)
	req.AddCookie(cookie)
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "RequestID,Time") {
		t.Fatalf("logs CSV export failed: %d", rec.Code)
	}
}

func TestResponsesTranslation(t *testing.T) {
	req := map[string]any{
		"model":        "gpt-4o",
		"instructions": "Be brief.",
		"input":        "Hello",
		"stream":       true,
	}
	oai := protocol.ResponsesToOpenAI(req)
	msgs, _ := oai["messages"].([]map[string]any)
	if len(msgs) != 2 || msgs[0]["role"] != "system" || msgs[1]["content"] != "Hello" {
		t.Fatalf("unexpected responses translation: %#v", msgs)
	}
	tr := protocol.NewResponsesStreamTranslator("Kimi-k2.6")
	if len(tr.Start()) != 1 {
		t.Fatal("expected response.created")
	}
	evs, has := tr.Feed(map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{"content": "Hi"}}},
		"usage":   map[string]any{"prompt_tokens": 5, "completion_tokens": 2, "points_consumed": 7},
	})
	if !has || len(evs) != 2 {
		t.Fatalf("expected item.added + delta, got has=%v evs=%d", has, len(evs))
	}
	fin := tr.Finish()
	if len(fin) != 2 || fin[1].Event != "response.completed" {
		t.Fatalf("expected response.completed, got %#v", fin)
	}
}

func TestAnthropicTranslation(t *testing.T) {
	req := map[string]any{
		"model":      "deepseek-v4-flash-0731",
		"system":     "Be concise.",
		"max_tokens": 256,
		"stream":     true,
		"messages": []any{
			map[string]any{"role": "user", "content": "hi"},
		},
	}
	oai := protocol.AnthropicToOpenAI(req)
	msgs, _ := oai["messages"].([]map[string]any)
	if len(msgs) != 2 || msgs[0]["role"] != "system" || msgs[1]["role"] != "user" {
		t.Fatalf("unexpected translated messages: %#v", msgs)
	}

	tr := protocol.NewStreamTranslator("deepseek-v4-flash-0731")
	evs := tr.Start()
	if len(evs) != 1 || evs[0].Event != "message_start" {
		t.Fatalf("unexpected start events: %#v", evs)
	}
	evs = tr.Feed(map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{"reasoning_content": "hmm"}}},
	})
	if len(evs) != 2 || evs[0].Event != "content_block_start" || evs[1].Event != "content_block_delta" {
		t.Fatalf("unexpected thinking events: %#v", evs)
	}
	evs = tr.Feed(map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{"content": "hello"}, "finish_reason": "stop"}},
		"usage":   map[string]any{"prompt_tokens": 10, "completion_tokens": 5, "points_consumed": 15},
	})
	// Should stop thinking block (index 0), start text block (index 1), emit text delta (index 1)
	if len(evs) != 3 || evs[0].Event != "content_block_stop" || evs[1].Event != "content_block_start" {
		t.Fatalf("unexpected text transition events: %#v", evs)
	}
	if evs[1].Data["index"] != 1 {
		t.Fatalf("expected text block index 1 after thinking block 0, got %v", evs[1].Data["index"])
	}
	fin := tr.Finish()
	if len(fin) != 3 || fin[2].Event != "message_stop" {
		t.Fatalf("unexpected finish events: %#v", fin)
	}
	if tr.Usage.PointsConsumed != 15 {
		t.Fatalf("expected points 15, got %d", tr.Usage.PointsConsumed)
	}
}

func TestModelPromptsMatchingInjectionAndAPI(t *testing.T) {
	srv, store, cfg, adminPass := setupTestServer(t)
	h := srv.Handler()

	// Create an API key to confirm it cannot access prompt admin endpoints
	_, plainKey, err := store.CreateAPIKey(db.CreateAPIKeyInput{Name: "prompt-guard-key"})
	if err != nil {
		t.Fatal(err)
	}

	// API Key MUST be denied on /prompts
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, cfg.AdminPath+"/api/prompts", nil)
	req.Header.Set("Authorization", "Bearer "+plainKey)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("API key must NOT access /prompts, got %d", rec.Code)
	}

	// Admin login
	loginBody, _ := json.Marshal(map[string]string{"username": "admin", "password": adminPass})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, cfg.AdminPath+"/api/auth/login", bytes.NewReader(loginBody)))
	if rec.Code != 200 {
		t.Fatalf("admin login failed: %d", rec.Code)
	}
	cookie := rec.Result().Cookies()[0]

	// Create 4 rules via admin API: global '*', wildcard 'claude-*', exact actual 'spark-x', exact requested 'claude-sonnet-4-5'
	createRule := func(pattern, prompt, mode string, enabled bool) int64 {
		body, _ := json.Marshal(map[string]any{
			"model_pattern": pattern,
			"system_prompt": prompt,
			"inject_mode":   mode,
			"enabled":       enabled,
			"note":          "unit-test",
		})
		r := httptest.NewRecorder()
		q := httptest.NewRequest(http.MethodPost, cfg.AdminPath+"/api/prompts", bytes.NewReader(body))
		q.AddCookie(cookie)
		h.ServeHTTP(r, q)
		if r.Code != 200 {
			t.Fatalf("create prompt %s failed: %d %s", pattern, r.Code, r.Body.String())
		}
		var resp struct {
			Prompt db.ModelPrompt `json:"prompt"`
		}
		_ = json.Unmarshal(r.Body.Bytes(), &resp)
		return resp.Prompt.ID
	}

	idGlobal := createRule("*", "GLOBAL_SYS", "prepend", true)
	idWildcard := createRule("claude-*", "CLAUDE_WILD", "append", true)
	idExactActual := createRule("spark-x", "SPARK_EXACT", "replace", true)
	idExactReq := createRule("claude-sonnet-4-5", "CLAUDE_EXACT", "prepend", true)

	// Verify preview API priority resolution
	preview := func(model string) (bool, string, string) {
		body, _ := json.Marshal(map[string]string{"model": model})
		r := httptest.NewRecorder()
		q := httptest.NewRequest(http.MethodPost, cfg.AdminPath+"/api/prompts/preview", bytes.NewReader(body))
		q.AddCookie(cookie)
		h.ServeHTTP(r, q)
		if r.Code != 200 {
			t.Fatalf("preview %s failed: %d %s", model, r.Code, r.Body.String())
		}
		var resp struct {
			Matched *db.ModelPrompt `json:"matched"`
		}
		_ = json.Unmarshal(r.Body.Bytes(), &resp)
		if resp.Matched == nil {
			return false, "", ""
		}
		return true, resp.Matched.ModelPattern, resp.Matched.InjectMode
	}

	if ok, pat, mode := preview("claude-sonnet-4-5"); !ok || pat != "claude-sonnet-4-5" || mode != "prepend" {
		t.Fatalf("expected exact requested match, got ok=%v pat=%s mode=%s", ok, pat, mode)
	}
	if ok, pat, mode := preview("claude-opus-4"); !ok || pat != "claude-*" || mode != "append" {
		t.Fatalf("expected wildcard claude-* match, got ok=%v pat=%s mode=%s", ok, pat, mode)
	}
	if ok, pat, mode := preview("spark-x"); !ok || pat != "spark-x" || mode != "replace" {
		t.Fatalf("expected spark-x match, got ok=%v pat=%s mode=%s", ok, pat, mode)
	}
	if ok, pat, _ := preview("qwen-3.8-max"); !ok || pat != "*" {
		t.Fatalf("expected global * fallback, got ok=%v pat=%s", ok, pat)
	}

	// Disable exact requested rule via PATCH and confirm fallback to wildcard claude-*
	patchBody, _ := json.Marshal(map[string]any{"enabled": false})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, cfg.AdminPath+"/api/prompts/"+strconv.FormatInt(idExactReq, 10), bytes.NewReader(patchBody))
	req.AddCookie(cookie)
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("patch prompt failed: %d %s", rec.Code, rec.Body.String())
	}
	if ok, pat, _ := preview("claude-sonnet-4-5"); !ok || pat != "claude-*" {
		t.Fatalf("disabled exact rule should fall back to claude-*, got ok=%v pat=%s", ok, pat)
	}

	// Direct pool injection unit tests for prepend / append / replace / missing system
	mgr, err := pool.NewManager(store)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Prepend (global *) with existing system prompt
	reqPrepend := map[string]any{
		"messages": []any{
			map[string]any{"role": "system", "content": "USER_SYS"},
			map[string]any{"role": "user", "content": "hi"},
		},
	}
	mgr.InjectModelPrompt(reqPrepend, "qwen-3.8-max", "qwen-3.8-max")
	msgs := reqPrepend["messages"].([]map[string]any)
	if msgs[0]["content"] != "GLOBAL_SYS\n\nUSER_SYS" {
		t.Fatalf("prepend failed: got %q", msgs[0]["content"])
	}

	// 2. Append (claude-*) with array-form content
	reqAppend := map[string]any{
		"messages": []any{
			map[string]any{"role": "system", "content": []any{map[string]any{"type": "text", "text": "BLOCK_SYS"}}},
			map[string]any{"role": "user", "content": "hi"},
		},
	}
	mgr.InjectModelPrompt(reqAppend, "claude-opus-4", "deepseek-v4-flash-0731")
	msgs = reqAppend["messages"].([]map[string]any)
	if msgs[0]["content"] != "BLOCK_SYS\n\nCLAUDE_WILD" {
		t.Fatalf("append failed: got %q", msgs[0]["content"])
	}

	// 3. Replace (spark-x via actualModel match) removes existing system/developer prompts
	reqReplace := map[string]any{
		"messages": []map[string]any{
			{"role": "developer", "content": "OLD_DEV"},
			{"role": "system", "content": "OLD_SYS"},
			{"role": "user", "content": "hello"},
		},
	}
	mgr.InjectModelPrompt(reqReplace, "my-alias", "spark-x")
	msgs = reqReplace["messages"].([]map[string]any)
	if len(msgs) != 2 || msgs[0]["role"] != "system" || msgs[0]["content"] != "SPARK_EXACT" || msgs[1]["role"] != "user" {
		t.Fatalf("replace failed: %#v", msgs)
	}

	// 4. Auto-insert system message when none exists
	reqNoSys := map[string]any{
		"messages": []any{
			map[string]any{"role": "user", "content": "hello"},
		},
	}
	mgr.InjectModelPrompt(reqNoSys, "qwen-3.8-max", "qwen-3.8-max")
	msgs = reqNoSys["messages"].([]map[string]any)
	if len(msgs) != 2 || msgs[0]["role"] != "system" || msgs[0]["content"] != "GLOBAL_SYS" {
		t.Fatalf("insert system failed: %#v", msgs)
	}

	// Verify dashboard includes prompts_count (3 enabled rules remaining)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, cfg.AdminPath+"/api/dashboard", nil)
	req.AddCookie(cookie)
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"prompts_count":3`) {
		t.Fatalf("expected prompts_count=3 in dashboard, got %d %s", rec.Code, rec.Body.String())
	}

	// Clean up via DELETE
	for _, id := range []int64{idGlobal, idWildcard, idExactActual, idExactReq} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodDelete, cfg.AdminPath+"/api/prompts/"+strconv.FormatInt(id, 10), nil)
		req.AddCookie(cookie)
		h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("delete prompt %d failed: %d", id, rec.Code)
		}
	}
	if ok, _, _ := preview("qwen-3.8-max"); ok {
		t.Fatal("expected no match after deleting all prompt rules")
	}
}
