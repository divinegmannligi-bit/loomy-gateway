package server

import (
	"bytes"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"loomy-gateway/internal/config"
	"loomy-gateway/internal/db"
	"loomy-gateway/internal/pool"
	"loomy-gateway/internal/security"
	"loomy-gateway/internal/web"
)

type Server struct {
	cfg       *config.Config
	store     *db.Store
	pool      *pool.Manager
	limiter   *security.LoginLimiter
	rpm       *security.RPMLimiter
	webFS     fs.FS
	indexHTML []byte
}

func New(cfg *config.Config, store *db.Store, poolMgr *pool.Manager) (*Server, error) {
	distFS, err := web.DistFS()
	if err != nil {
		return nil, err
	}
	rawIndex, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		rawIndex = []byte("<!doctype html><html><body>UI bundle missing</body></html>")
	}
	metaTag := `<meta name="loomy-admin-base" content="` + cfg.AdminPath + `">`
	injected := bytes.Replace(rawIndex, []byte("</head>"), []byte("  "+metaTag+"\n</head>"), 1)
	if bytes.Equal(injected, rawIndex) {
		injected = append([]byte(metaTag), rawIndex...)
	}

	return &Server{
		cfg:       cfg,
		store:     store,
		pool:      poolMgr,
		limiter:   security.NewLoginLimiter(5, 15*time.Minute, 15*time.Minute),
		rpm:       security.NewRPMLimiter(),
		webFS:     distFS,
		indexHTML: injected,
	}, nil
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(s.route)
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	cleanPath := path.Clean("/" + r.URL.Path)

	// 1. Minimal health probe (public, zero sensitive info)
	if cleanPath == "/health" || cleanPath == "/v1/health" {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			s.handleHealth(w, r)
			return
		}
		http.NotFound(w, r)
		return
	}

	// 2. Hidden admin console & API strictly under cfg.AdminPath
	adminBase := s.cfg.AdminPath
	if cleanPath == adminBase || strings.HasPrefix(cleanPath, adminBase+"/") {
		if cleanPath == adminBase {
			if !strings.HasSuffix(r.URL.Path, "/") {
				http.Redirect(w, r, adminBase+"/", http.StatusTemporaryRedirect)
				return
			}
			s.serveAdminSPA(w, r, "/")
			return
		}
		sub := strings.TrimPrefix(cleanPath, adminBase)
		if strings.HasPrefix(sub, "/api/") {
			s.routeAdminAPI(w, r, strings.TrimPrefix(sub, "/api"))
			return
		}
		s.serveAdminSPA(w, r, sub)
		return
	}

	// 3. OpenAI Chat, OpenAI Responses (Codex CLI) & Anthropic Messages surface
	apiPath := normalizeGatewayPath(cleanPath)
	switch apiPath {
	case "/v1/models":
		if r.Method == http.MethodGet || r.Method == http.MethodOptions {
			s.requireAPIKey(false, false, s.handleModels)(w, r)
			return
		}
	case "/v1/chat/completions":
		if r.Method == http.MethodPost || r.Method == http.MethodOptions {
			s.requireAPIKey(false, true, s.handleChatCompletions)(w, r)
			return
		}
	case "/v1/responses":
		if r.Method == http.MethodPost || r.Method == http.MethodOptions {
			s.requireAPIKey(false, true, s.handleOpenAIResponses)(w, r)
			return
		}
	case "/v1/messages":
		if r.Method == http.MethodPost || r.Method == http.MethodOptions {
			s.requireAPIKey(true, true, s.handleAnthropicMessages)(w, r)
			return
		}
	case "/v1/embeddings":
		if r.Method == http.MethodPost || r.Method == http.MethodOptions {
			s.requireAPIKey(false, true, s.handlePassthrough("embeddings"))(w, r)
			return
		}
	case "/v1/images/generations":
		if r.Method == http.MethodPost || r.Method == http.MethodOptions {
			s.requireAPIKey(false, true, s.handlePassthrough("images/generations"))(w, r)
			return
		}
	}

	// 4. Stealth 404 for root "/", "/panel", "/admin", "/v1/admin/*", and all unknown paths
	writeSecurityHeaders(w, false)
	http.NotFound(w, r)
}

func normalizeGatewayPath(p string) string {
	for strings.Contains(p, "/v1/v1") {
		p = strings.ReplaceAll(p, "/v1/v1", "/v1")
	}
	switch p {
	case "/models", "/chat/completions", "/responses", "/messages", "/embeddings", "/images/generations":
		return "/v1" + p
	}
	return p
}

func (s *Server) routeAdminAPI(w http.ResponseWriter, r *http.Request, sub string) {
	writeSecurityHeaders(w, true)

	if sub == "/auth/login" && r.Method == http.MethodPost {
		s.handleAdminLogin(w, r)
		return
	}
	if sub == "/auth/logout" && r.Method == http.MethodPost {
		s.handleAdminLogout(w, r)
		return
	}

	s.requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case sub == "/auth/me" && r.Method == http.MethodGet:
			s.handleAdminMe(w, r)
		case sub == "/auth/password" && r.Method == http.MethodPost:
			s.handleAdminUpdatePassword(w, r)
		case sub == "/dashboard" && r.Method == http.MethodGet:
			s.handleAdminDashboard(w, r)
		case sub == "/models/refresh" && r.Method == http.MethodPost:
			s.handleAdminRefreshModels(w, r)

		// Model mappings
		case sub == "/mappings" && r.Method == http.MethodGet:
			s.handleAdminListMappings(w, r)
		case sub == "/mappings" && r.Method == http.MethodPost:
			s.handleAdminUpsertMapping(w, r)
		case sub == "/mappings/presets" && r.Method == http.MethodPost:
			s.handleAdminMappingPresets(w, r)
		case strings.HasPrefix(sub, "/mappings/"):
			id, err := strconv.ParseInt(strings.TrimPrefix(sub, "/mappings/"), 10, 64)
			if err != nil || id <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的映射 ID"})
				return
			}
			s.handleAdminMappingItem(w, r, id)

		// Model system prompts
		case sub == "/prompts" && r.Method == http.MethodGet:
			s.handleAdminListPrompts(w, r)
		case sub == "/prompts" && r.Method == http.MethodPost:
			s.handleAdminUpsertPrompt(w, r)
		case sub == "/prompts/preview" && r.Method == http.MethodPost:
			s.handleAdminPromptPreview(w, r)
		case strings.HasPrefix(sub, "/prompts/"):
			id, err := strconv.ParseInt(strings.TrimPrefix(sub, "/prompts/"), 10, 64)
			if err != nil || id <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的提示词 ID"})
				return
			}
			s.handleAdminPromptItem(w, r, id)

		// Accounts
		case sub == "/accounts" && r.Method == http.MethodGet:
			s.handleAdminListAccounts(w, r)
		case sub == "/accounts" && r.Method == http.MethodPost:
			s.handleAdminAddAccount(w, r)
		case sub == "/accounts/import" && r.Method == http.MethodPost:
			s.handleAdminImportAccounts(w, r)
		case sub == "/accounts/batch" && r.Method == http.MethodPost:
			s.handleAdminBatchAccounts(w, r)
		case sub == "/accounts/sms/send" && r.Method == http.MethodPost:
			s.handleAdminSendSMS(w, r)
		case sub == "/accounts/sms/verify" && r.Method == http.MethodPost:
			s.handleAdminVerifySMS(w, r)
		case sub == "/accounts/refresh-all" && r.Method == http.MethodPost:
			s.handleAdminRefreshAllQuotas(w, r)
		case strings.HasPrefix(sub, "/accounts/"):
			rest := strings.TrimPrefix(sub, "/accounts/")
			parts := strings.Split(rest, "/")
			id, err := strconv.ParseInt(parts[0], 10, 64)
			if err != nil || id <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的账号 ID"})
				return
			}
			action := ""
			if len(parts) > 1 {
				action = parts[1]
			}
			s.handleAdminAccountAction(w, r, id, action)

		// API Keys
		case sub == "/keys" && r.Method == http.MethodGet:
			s.handleAdminListKeys(w, r)
		case sub == "/keys" && r.Method == http.MethodPost:
			s.handleAdminCreateKey(w, r)
		case strings.HasPrefix(sub, "/keys/"):
			rest := strings.TrimPrefix(sub, "/keys/")
			parts := strings.Split(rest, "/")
			id, err := strconv.ParseInt(parts[0], 10, 64)
			if err != nil || id <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "无效的 Key ID"})
				return
			}
			action := ""
			if len(parts) > 1 {
				action = parts[1]
			}
			s.handleAdminKeyItem(w, r, id, action)

		// Logs
		case sub == "/logs" && r.Method == http.MethodGet:
			s.handleAdminLogs(w, r)
		case sub == "/logs/export" && r.Method == http.MethodGet:
			s.handleAdminExportLogsCSV(w, r)
		case sub == "/logs" && r.Method == http.MethodDelete:
			s.handleAdminClearLogs(w, r)

		// Playground
		case sub == "/playground/chat" && r.Method == http.MethodPost:
			s.handleAdminPlaygroundChat(w, r)

		// Settings & Alerts
		case sub == "/settings" && r.Method == http.MethodGet:
			s.handleAdminGetSettings(w, r)
		case sub == "/settings" && r.Method == http.MethodPut:
			s.handleAdminSaveSettings(w, r)
		case sub == "/alerts/test" && r.Method == http.MethodPost:
			s.handleAdminTestAlert(w, r)

		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "未知接口"})
		}
	})(w, r)
}

func (s *Server) serveAdminSPA(w http.ResponseWriter, r *http.Request, sub string) {
	writeSecurityHeaders(w, false)
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	rel := strings.TrimPrefix(sub, "/")
	if rel != "" && rel != "index.html" {
		if f, err := s.webFS.Open(rel); err == nil {
			stat, serr := f.Stat()
			f.Close()
			if serr == nil && !stat.IsDir() {
				if strings.HasPrefix(rel, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/" + rel
				http.FileServer(http.FS(s.webFS)).ServeHTTP(w, r2)
				return
			}
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(s.indexHTML)
	}
}
