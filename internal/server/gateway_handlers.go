package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"loomy-gateway/internal/db"
	"loomy-gateway/internal/loomy"
	"loomy-gateway/internal/pool"
	"loomy-gateway/internal/protocol"
)

func isAccountFaultStatus(status int) bool {
	return status == 401 || status == 402 || status == 403 || status == 429
}

func isFatalRequestStatus(status int) bool {
	return status == 400 || status == 404 || status == 422
}

func newRequestID() string {
	return "req_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
}

func keyGroup(key *db.APIKey) string {
	if key == nil {
		return ""
	}
	return key.AccountGroup
}

func keyAllowsRequestedOrActual(key *db.APIKey, requested, actual string) bool {
	if key == nil || len(key.AllowedModels) == 0 {
		return true
	}
	return key.AllowsModel(requested) || key.AllowsModel(actual)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeSecurityHeaders(w, false)
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	key := apiKeyFromCtx(r.Context())
	models := s.pool.Catalogue()
	filtered := make([]map[string]any, 0, len(models))
	for _, m := range models {
		id, _ := m["id"].(string)
		mappedTo, _ := m["mapped_to"].(string)
		if key == nil || key.AllowsModel(id) || (mappedTo != "" && key.AllowsModel(mappedTo)) {
			filtered = append(filtered, m)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"object": "list",
		"data":   filtered,
	})
}

func (s *Server) handlePassthrough(suffix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := apiKeyFromCtx(r.Context())
		reqID := newRequestID()
		w.Header().Set("X-Request-ID", reqID)

		rawBody, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
		if err != nil {
			writeOpenAIError(w, http.StatusBadRequest, "读取请求体失败", "invalid_request_error")
			return
		}
		var reqObj map[string]any
		if len(rawBody) > 0 {
			if err := json.Unmarshal(rawBody, &reqObj); err != nil {
				writeOpenAIError(w, http.StatusBadRequest, "请求体不是合法 JSON", "invalid_request_error")
				return
			}
		}
		reqModel := ""
		model := ""
		if reqObj != nil {
			if m, _ := reqObj["model"].(string); m != "" {
				reqModel = m
				model, _ = s.pool.ResolveModel(m)
				reqObj["model"] = model
				rawBody, _ = json.Marshal(reqObj)
			}
		}
		if model != "" && !keyAllowsRequestedOrActual(key, reqModel, model) {
			writeOpenAIError(w, http.StatusForbidden, "当前 API Key 无权调用该模型: "+reqModel, "permission_error")
			return
		}

		started := time.Now()
		acc, err := s.pool.Acquire(r.Context(), keyGroup(key), nil)
		if err != nil {
			writeOpenAIError(w, http.StatusServiceUnavailable, err.Error(), "account_pool_error")
			return
		}
		status, hdrs, data, callErr := s.pool.GatewayClient().Call(r.Context(), acc.Session, http.MethodPost, suffix, rawBody, nil, acc.ProxyURL)
		latMs := time.Since(started).Milliseconds()

		var usage loomy.UsageStats
		errMsg := ""
		if callErr != nil {
			status = http.StatusBadGateway
			errMsg = callErr.Error()
			s.pool.ReportFailure(acc.ID, status, errMsg)
			s.recordRequest(reqID, key, acc, "openai", reqModel, model, false, status, latMs, 0, 0, usage, s.clientIP(r), errMsg)
			writeOpenAIError(w, http.StatusBadGateway, "上游调用失败: "+errMsg, "upstream_error")
			return
		}
		if status >= 400 {
			errMsg = snippet(data, 200)
			if isAccountFaultStatus(status) {
				s.pool.ReportFailure(acc.ID, status, errMsg)
			}
		} else {
			var parsed map[string]any
			if json.Unmarshal(data, &parsed) == nil {
				usage = loomy.ExtractUsageFromMap(parsed)
			}
			s.pool.ReportSuccess(acc.ID, usage)
		}
		s.recordRequest(reqID, key, acc, "openai", reqModel, model, false, status, latMs, 0, 0, usage, s.clientIP(r), errMsg)

		if ct := hdrs.Get("Content-Type"); ct != "" {
			w.Header().Set("Content-Type", ct)
		} else {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}
		w.WriteHeader(status)
		_, _ = w.Write(data)
	}
}

func (s *Server) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	key := apiKeyFromCtx(r.Context())
	s.executeOpenAIChat(w, r, key, "openai")
}

func (s *Server) executeOpenAIChat(w http.ResponseWriter, r *http.Request, key *db.APIKey, dialect string) {
	reqID := newRequestID()
	w.Header().Set("X-Request-ID", reqID)

	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "读取请求体失败", "invalid_request_error")
		return
	}
	var req map[string]any
	if err := json.Unmarshal(rawBody, &req); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "请求体不是合法 JSON", "invalid_request_error")
		return
	}

	reqModel, _ := req["model"].(string)
	model, _ := s.pool.ResolveModel(reqModel)
	if !keyAllowsRequestedOrActual(key, reqModel, model) {
		writeOpenAIError(w, http.StatusForbidden, "当前 API Key 无权调用该模型: "+reqModel, "permission_error")
		return
	}
	req["model"] = model
	s.pool.InjectModelPrompt(req, reqModel, model)
	stream, _ := req["stream"].(bool)

	extra := make(map[string]string)
	for src, dst := range map[string]string{
		"chat_id":         "ChatId",
		"msg_id":          "MsgId",
		"turn_id":         "TurnId",
		"request_purpose": "X-Loomy-Request-Purpose",
	} {
		if v, ok := req[src]; ok {
			if str, ok := v.(string); ok && str != "" {
				extra[dst] = str
			}
			delete(req, src)
		}
	}

	payload, _ := json.Marshal(req)
	maxAttempts := s.pool.Settings().MaxRetries + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	if stream {
		s.executeOpenAIStream(w, r, reqID, key, dialect, reqModel, model, payload, extra, maxAttempts)
		return
	}

	started := time.Now()
	tried := make(map[int64]bool)
	var lastStatus int
	var lastData []byte
	var lastAcc *db.Account
	var lastErr string
	retries := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			retries++
		}
		acc, err := s.pool.Acquire(r.Context(), keyGroup(key), tried)
		if err != nil {
			if lastErr == "" {
				lastErr = err.Error()
			}
			if errors.Is(err, pool.ErrNoAvailableAccount) && attempt == 0 {
				s.recordRequest(reqID, key, nil, dialect, reqModel, model, false, http.StatusServiceUnavailable, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
				writeOpenAIError(w, http.StatusServiceUnavailable, err.Error(), "account_pool_error")
				return
			}
			break
		}
		tried[acc.ID] = true
		lastAcc = acc

		status, _, data, callErr := s.pool.GatewayClient().Call(r.Context(), acc.Session, http.MethodPost, "chat/completions", payload, extra, acc.ProxyURL)
		if callErr != nil {
			if r.Context().Err() != nil {
				return
			}
			lastStatus = http.StatusBadGateway
			lastErr = callErr.Error()
			continue
		}
		if status == http.StatusOK {
			var parsed map[string]any
			_ = json.Unmarshal(data, &parsed)
			usage := loomy.ExtractUsageFromMap(parsed)
			s.pool.ReportSuccess(acc.ID, usage)
			lat := time.Since(started).Milliseconds()
			s.recordRequest(reqID, key, acc, dialect, reqModel, model, false, status, lat, lat, retries, usage, s.clientIP(r), "")
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
			return
		}
		lastStatus = status
		lastData = data
		lastErr = snippet(data, 240)
		if isAccountFaultStatus(status) {
			s.pool.ReportFailure(acc.ID, status, lastErr)
		}
		if isFatalRequestStatus(status) {
			break
		}
	}

	if lastStatus == 0 {
		lastStatus = http.StatusBadGateway
	}
	s.recordRequest(reqID, key, lastAcc, dialect, reqModel, model, false, lastStatus, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
	if len(lastData) > 0 && json.Valid(lastData) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(lastStatus)
		_, _ = w.Write(lastData)
		return
	}
	if lastErr == "" {
		lastErr = "上游调用失败"
	}
	writeOpenAIError(w, lastStatus, lastErr, "upstream_error")
}

func (s *Server) executeOpenAIStream(w http.ResponseWriter, r *http.Request, reqID string, key *db.APIKey, dialect, reqModel, model string, payload []byte, extra map[string]string, maxAttempts int) {
	started := time.Now()
	tried := make(map[int64]bool)
	var resp *http.Response
	var acc *db.Account
	var lastStatus int
	var lastData []byte
	var lastErr string
	retries := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			retries++
		}
		a, err := s.pool.Acquire(r.Context(), keyGroup(key), tried)
		if err != nil {
			if lastErr == "" {
				lastErr = err.Error()
			}
			if errors.Is(err, pool.ErrNoAvailableAccount) && attempt == 0 {
				s.recordRequest(reqID, key, nil, dialect, reqModel, model, true, http.StatusServiceUnavailable, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
				writeOpenAIError(w, http.StatusServiceUnavailable, err.Error(), "account_pool_error")
				return
			}
			break
		}
		tried[a.ID] = true
		acc = a

		upResp, callErr := s.pool.GatewayClient().OpenStream(r.Context(), a.Session, "chat/completions", payload, extra, a.ProxyURL)
		if callErr != nil {
			if r.Context().Err() != nil {
				return
			}
			lastStatus = http.StatusBadGateway
			lastErr = callErr.Error()
			continue
		}
		if upResp.StatusCode == http.StatusOK {
			resp = upResp
			break
		}
		data, _ := io.ReadAll(io.LimitReader(upResp.Body, 1<<20))
		upResp.Body.Close()
		lastStatus = upResp.StatusCode
		lastData = data
		lastErr = snippet(data, 240)
		if isAccountFaultStatus(lastStatus) {
			s.pool.ReportFailure(a.ID, lastStatus, lastErr)
		}
		if isFatalRequestStatus(lastStatus) {
			break
		}
	}

	if resp == nil {
		if lastStatus == 0 {
			lastStatus = http.StatusBadGateway
		}
		s.recordRequest(reqID, key, acc, dialect, reqModel, model, true, lastStatus, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
		if len(lastData) > 0 && json.Valid(lastData) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(lastStatus)
			_, _ = w.Write(lastData)
			return
		}
		if lastErr == "" {
			lastErr = "所有可用账号均请求失败"
		}
		writeOpenAIError(w, lastStatus, lastErr, "upstream_error")
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	flusher, canFlush := w.(http.Flusher)
	var usage loomy.UsageStats
	var lineBuf bytes.Buffer
	var ttftMs int64
	buf := make([]byte, 4096)

	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			chunk := buf[:n]
			if _, werr := w.Write(chunk); werr != nil {
				break
			}
			if canFlush {
				flusher.Flush()
			}
			lineBuf.Write(chunk)
			for {
				b := lineBuf.Bytes()
				idx := bytes.IndexByte(b, '\n')
				if idx < 0 {
					break
				}
				line := make([]byte, idx)
				copy(line, b[:idx])
				lineBuf.Next(idx + 1)
				if hasContent := loomy.FoldSSEUsage(line, &usage); hasContent && ttftMs == 0 {
					ttftMs = time.Since(started).Milliseconds()
				}
			}
		}
		if readErr != nil {
			break
		}
	}
	if lineBuf.Len() > 0 {
		if hasContent := loomy.FoldSSEUsage(lineBuf.Bytes(), &usage); hasContent && ttftMs == 0 {
			ttftMs = time.Since(started).Milliseconds()
		}
	}
	s.pool.ReportSuccess(acc.ID, usage)
	s.recordRequest(reqID, key, acc, dialect, reqModel, model, true, http.StatusOK, time.Since(started).Milliseconds(), ttftMs, retries, usage, s.clientIP(r), "")
}

// --- OpenAI Responses API (/v1/responses, Codex CLI compatible) ---

func (s *Server) handleOpenAIResponses(w http.ResponseWriter, r *http.Request) {
	key := apiKeyFromCtx(r.Context())
	reqID := newRequestID()
	w.Header().Set("X-Request-ID", reqID)

	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "读取请求体失败", "invalid_request_error")
		return
	}
	var req map[string]any
	if err := json.Unmarshal(rawBody, &req); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "请求体不是合法 JSON", "invalid_request_error")
		return
	}
	oaiPayload := protocol.ResponsesToOpenAI(req)
	reqModel, _ := oaiPayload["model"].(string)
	model, _ := s.pool.ResolveModel(reqModel)
	if !keyAllowsRequestedOrActual(key, reqModel, model) {
		writeOpenAIError(w, http.StatusForbidden, "当前 API Key 无权调用该模型: "+reqModel, "permission_error")
		return
	}
	oaiPayload["model"] = model
	s.pool.InjectModelPrompt(oaiPayload, reqModel, model)
	stream, _ := req["stream"].(bool)
	bodyBytes, _ := json.Marshal(oaiPayload)

	maxAttempts := s.pool.Settings().MaxRetries + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	if stream {
		s.executeResponsesStream(w, r, reqID, key, reqModel, model, bodyBytes, maxAttempts)
		return
	}

	started := time.Now()
	tried := make(map[int64]bool)
	var lastStatus int
	var lastAcc *db.Account
	var lastErr string
	retries := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			retries++
		}
		acc, err := s.pool.Acquire(r.Context(), keyGroup(key), tried)
		if err != nil {
			if lastErr == "" {
				lastErr = err.Error()
			}
			if errors.Is(err, pool.ErrNoAvailableAccount) && attempt == 0 {
				s.recordRequest(reqID, key, nil, "responses", reqModel, model, false, http.StatusServiceUnavailable, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
				writeOpenAIError(w, http.StatusServiceUnavailable, err.Error(), "account_pool_error")
				return
			}
			break
		}
		tried[acc.ID] = true
		lastAcc = acc

		status, _, data, callErr := s.pool.GatewayClient().Call(r.Context(), acc.Session, http.MethodPost, "chat/completions", bodyBytes, nil, acc.ProxyURL)
		if callErr != nil {
			if r.Context().Err() != nil {
				return
			}
			lastStatus = http.StatusBadGateway
			lastErr = callErr.Error()
			continue
		}
		if status == http.StatusOK {
			var parsed map[string]any
			if err := json.Unmarshal(data, &parsed); err != nil {
				writeOpenAIError(w, http.StatusBadGateway, "上游返回非合法 JSON", "upstream_error")
				return
			}
			usage := loomy.ExtractUsageFromMap(parsed)
			s.pool.ReportSuccess(acc.ID, usage)
			lat := time.Since(started).Milliseconds()
			s.recordRequest(reqID, key, acc, "responses", reqModel, model, false, status, lat, lat, retries, usage, s.clientIP(r), "")
			writeJSON(w, http.StatusOK, protocol.OpenAIToResponses(parsed, model))
			return
		}
		lastStatus = status
		lastErr = snippet(data, 240)
		if isAccountFaultStatus(status) {
			s.pool.ReportFailure(acc.ID, status, lastErr)
		}
		if isFatalRequestStatus(status) {
			break
		}
	}

	if lastStatus == 0 {
		lastStatus = http.StatusBadGateway
	}
	if lastErr == "" {
		lastErr = "上游调用失败"
	}
	s.recordRequest(reqID, key, lastAcc, "responses", reqModel, model, false, lastStatus, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
	writeOpenAIError(w, lastStatus, lastErr, "upstream_error")
}

func (s *Server) executeResponsesStream(w http.ResponseWriter, r *http.Request, reqID string, key *db.APIKey, reqModel, model string, payload []byte, maxAttempts int) {
	started := time.Now()
	tried := make(map[int64]bool)
	var resp *http.Response
	var acc *db.Account
	var lastStatus int
	var lastErr string
	retries := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			retries++
		}
		a, err := s.pool.Acquire(r.Context(), keyGroup(key), tried)
		if err != nil {
			if lastErr == "" {
				lastErr = err.Error()
			}
			if errors.Is(err, pool.ErrNoAvailableAccount) && attempt == 0 {
				s.recordRequest(reqID, key, nil, "responses", reqModel, model, true, http.StatusServiceUnavailable, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
				writeOpenAIError(w, http.StatusServiceUnavailable, err.Error(), "account_pool_error")
				return
			}
			break
		}
		tried[a.ID] = true
		acc = a

		upResp, callErr := s.pool.GatewayClient().OpenStream(r.Context(), a.Session, "chat/completions", payload, nil, a.ProxyURL)
		if callErr != nil {
			if r.Context().Err() != nil {
				return
			}
			lastStatus = http.StatusBadGateway
			lastErr = callErr.Error()
			continue
		}
		if upResp.StatusCode == http.StatusOK {
			resp = upResp
			break
		}
		data, _ := io.ReadAll(io.LimitReader(upResp.Body, 1<<20))
		upResp.Body.Close()
		lastStatus = upResp.StatusCode
		lastErr = snippet(data, 240)
		if isAccountFaultStatus(lastStatus) {
			s.pool.ReportFailure(a.ID, lastStatus, lastErr)
		}
		if isFatalRequestStatus(lastStatus) {
			break
		}
	}

	if resp == nil {
		if lastStatus == 0 {
			lastStatus = http.StatusBadGateway
		}
		if lastErr == "" {
			lastErr = "所有可用账号均请求失败"
		}
		s.recordRequest(reqID, key, acc, "responses", reqModel, model, true, lastStatus, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
		writeOpenAIError(w, lastStatus, lastErr, "upstream_error")
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	flusher, canFlush := w.(http.Flusher)
	emit := func(ev protocol.SSEEvent) bool {
		_, err := io.WriteString(w, protocol.FormatJSONEvent(ev))
		if err != nil {
			return false
		}
		if canFlush {
			flusher.Flush()
		}
		return true
	}

	tr := protocol.NewResponsesStreamTranslator(model)
	for _, ev := range tr.Start() {
		if !emit(ev) {
			return
		}
	}

	var ttftMs int64
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	disconnected := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		body := strings.TrimSpace(line[5:])
		if body == "" || body == "[DONE]" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(body), &obj); err != nil {
			continue
		}
		evs, hasContent := tr.Feed(obj)
		if hasContent && ttftMs == 0 {
			ttftMs = time.Since(started).Milliseconds()
		}
		for _, ev := range evs {
			if !emit(ev) {
				disconnected = true
				break
			}
		}
		if disconnected {
			break
		}
	}
	if !disconnected {
		for _, ev := range tr.Finish() {
			if !emit(ev) {
				break
			}
		}
	}
	s.pool.ReportSuccess(acc.ID, tr.Usage)
	s.recordRequest(reqID, key, acc, "responses", reqModel, model, true, http.StatusOK, time.Since(started).Milliseconds(), ttftMs, retries, tr.Usage, s.clientIP(r), "")
}

// --- Anthropic Messages API (/v1/messages) ---

func (s *Server) handleAnthropicMessages(w http.ResponseWriter, r *http.Request) {
	key := apiKeyFromCtx(r.Context())
	reqID := newRequestID()
	w.Header().Set("X-Request-ID", reqID)

	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if err != nil {
		writeAnthropicError(w, http.StatusBadRequest, "failed to read request body", "invalid_request_error")
		return
	}
	var req map[string]any
	if err := json.Unmarshal(rawBody, &req); err != nil {
		writeAnthropicError(w, http.StatusBadRequest, "invalid JSON body", "invalid_request_error")
		return
	}
	oaiPayload := protocol.AnthropicToOpenAI(req)
	reqModel, _ := oaiPayload["model"].(string)
	model, _ := s.pool.ResolveModel(reqModel)
	if !keyAllowsRequestedOrActual(key, reqModel, model) {
		writeAnthropicError(w, http.StatusForbidden, "API key is not allowed to access model: "+reqModel, "permission_error")
		return
	}
	oaiPayload["model"] = model
	s.pool.InjectModelPrompt(oaiPayload, reqModel, model)
	stream, _ := req["stream"].(bool)
	bodyBytes, _ := json.Marshal(oaiPayload)

	maxAttempts := s.pool.Settings().MaxRetries + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	if stream {
		s.executeAnthropicStream(w, r, reqID, key, reqModel, model, bodyBytes, maxAttempts)
		return
	}

	started := time.Now()
	tried := make(map[int64]bool)
	var lastStatus int
	var lastAcc *db.Account
	var lastErr string
	retries := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			retries++
		}
		acc, err := s.pool.Acquire(r.Context(), keyGroup(key), tried)
		if err != nil {
			if lastErr == "" {
				lastErr = err.Error()
			}
			if errors.Is(err, pool.ErrNoAvailableAccount) && attempt == 0 {
				s.recordRequest(reqID, key, nil, "anthropic", reqModel, model, false, http.StatusServiceUnavailable, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
				writeAnthropicError(w, http.StatusServiceUnavailable, err.Error(), "api_error")
				return
			}
			break
		}
		tried[acc.ID] = true
		lastAcc = acc

		status, _, data, callErr := s.pool.GatewayClient().Call(r.Context(), acc.Session, http.MethodPost, "chat/completions", bodyBytes, nil, acc.ProxyURL)
		if callErr != nil {
			if r.Context().Err() != nil {
				return
			}
			lastStatus = http.StatusBadGateway
			lastErr = callErr.Error()
			continue
		}
		if status == http.StatusOK {
			var parsed map[string]any
			if err := json.Unmarshal(data, &parsed); err != nil {
				writeAnthropicError(w, http.StatusBadGateway, "invalid upstream JSON", "api_error")
				return
			}
			usage := loomy.ExtractUsageFromMap(parsed)
			s.pool.ReportSuccess(acc.ID, usage)
			lat := time.Since(started).Milliseconds()
			s.recordRequest(reqID, key, acc, "anthropic", reqModel, model, false, status, lat, lat, retries, usage, s.clientIP(r), "")
			writeJSON(w, http.StatusOK, protocol.OpenAIToAnthropic(parsed, model))
			return
		}
		lastStatus = status
		lastErr = snippet(data, 240)
		if isAccountFaultStatus(status) {
			s.pool.ReportFailure(acc.ID, status, lastErr)
		}
		if isFatalRequestStatus(status) {
			break
		}
	}

	if lastStatus == 0 {
		lastStatus = http.StatusBadGateway
	}
	if lastErr == "" {
		lastErr = "upstream request failed"
	}
	s.recordRequest(reqID, key, lastAcc, "anthropic", reqModel, model, false, lastStatus, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
	writeAnthropicError(w, lastStatus, lastErr, "api_error")
}

func (s *Server) executeAnthropicStream(w http.ResponseWriter, r *http.Request, reqID string, key *db.APIKey, reqModel, model string, payload []byte, maxAttempts int) {
	started := time.Now()
	tried := make(map[int64]bool)
	var resp *http.Response
	var acc *db.Account
	var lastStatus int
	var lastErr string
	retries := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			retries++
		}
		a, err := s.pool.Acquire(r.Context(), keyGroup(key), tried)
		if err != nil {
			if lastErr == "" {
				lastErr = err.Error()
			}
			if errors.Is(err, pool.ErrNoAvailableAccount) && attempt == 0 {
				s.recordRequest(reqID, key, nil, "anthropic", reqModel, model, true, http.StatusServiceUnavailable, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
				writeAnthropicError(w, http.StatusServiceUnavailable, err.Error(), "api_error")
				return
			}
			break
		}
		tried[a.ID] = true
		acc = a

		upResp, callErr := s.pool.GatewayClient().OpenStream(r.Context(), a.Session, "chat/completions", payload, nil, a.ProxyURL)
		if callErr != nil {
			if r.Context().Err() != nil {
				return
			}
			lastStatus = http.StatusBadGateway
			lastErr = callErr.Error()
			continue
		}
		if upResp.StatusCode == http.StatusOK {
			resp = upResp
			break
		}
		data, _ := io.ReadAll(io.LimitReader(upResp.Body, 1<<20))
		upResp.Body.Close()
		lastStatus = upResp.StatusCode
		lastErr = snippet(data, 240)
		if isAccountFaultStatus(lastStatus) {
			s.pool.ReportFailure(a.ID, lastStatus, lastErr)
		}
		if isFatalRequestStatus(lastStatus) {
			break
		}
	}

	if resp == nil {
		if lastStatus == 0 {
			lastStatus = http.StatusBadGateway
		}
		if lastErr == "" {
			lastErr = "all accounts failed"
		}
		s.recordRequest(reqID, key, acc, "anthropic", reqModel, model, true, lastStatus, time.Since(started).Milliseconds(), 0, retries, loomy.UsageStats{}, s.clientIP(r), lastErr)
		writeAnthropicError(w, lastStatus, lastErr, "api_error")
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	flusher, canFlush := w.(http.Flusher)
	emit := func(ev protocol.SSEEvent) bool {
		b, _ := json.Marshal(ev.Data)
		_, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Event, string(b))
		if err != nil {
			return false
		}
		if canFlush {
			flusher.Flush()
		}
		return true
	}

	tr := protocol.NewStreamTranslator(model)
	for _, ev := range tr.Start() {
		if !emit(ev) {
			return
		}
	}

	var ttftMs int64
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	disconnected := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		body := strings.TrimSpace(line[5:])
		if body == "" || body == "[DONE]" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(body), &obj); err != nil {
			continue
		}
		evs := tr.Feed(obj)
		if len(evs) > 0 && ttftMs == 0 {
			ttftMs = time.Since(started).Milliseconds()
		}
		for _, ev := range evs {
			if !emit(ev) {
				disconnected = true
				break
			}
		}
		if disconnected {
			break
		}
	}
	if !disconnected {
		for _, ev := range tr.Finish() {
			if !emit(ev) {
				break
			}
		}
	}
	s.pool.ReportSuccess(acc.ID, tr.Usage)
	s.recordRequest(reqID, key, acc, "anthropic", reqModel, model, true, http.StatusOK, time.Since(started).Milliseconds(), ttftMs, retries, tr.Usage, s.clientIP(r), "")
}

func (s *Server) recordRequest(reqID string, key *db.APIKey, acc *db.Account, dialect, reqModel, model string, stream bool, statusCode int, latencyMs, ttftMs int64, retryCount int, usage loomy.UsageStats, ip, errMsg string) {
	var keyID *int64
	keyName := ""
	if key != nil {
		id := key.ID
		keyID = &id
		keyName = key.Name
		_ = s.store.RecordAPIKeyUsage(key.ID, usage.PointsConsumed, usage.PromptTokens, usage.CompletionTokens)
	}
	var accID *int64
	accName := ""
	if acc != nil {
		id := acc.ID
		accID = &id
		accName = acc.Name
	}
	_ = s.store.InsertRequestLog(db.RequestLog{
		RequestID:        reqID,
		CreatedAt:        time.Now().Unix(),
		APIKeyID:         keyID,
		APIKeyName:       keyName,
		AccountID:        accID,
		AccountName:      accName,
		Dialect:          dialect,
		RequestedModel:   reqModel,
		Model:            model,
		Stream:           stream,
		StatusCode:       statusCode,
		LatencyMs:        latencyMs,
		TTFTMs:           ttftMs,
		RetryCount:       retryCount,
		PromptTokens:     usage.PromptTokens,
		CompletionTokens: usage.CompletionTokens,
		ReasoningTokens:  usage.ReasoningTokens,
		PointsConsumed:   usage.PointsConsumed,
		ClientIP:         ip,
		ErrorMsg:         errMsg,
	})
}

func snippet(b []byte, max int) string {
	s := strings.TrimSpace(string(b))
	if len(s) > max {
		return s[:max]
	}
	return s
}

func parseCtxTimeout(ctx context.Context, sec int) (context.Context, context.CancelFunc) {
	if sec <= 0 {
		sec = 60
	}
	return context.WithTimeout(ctx, time.Duration(sec)*time.Second)
}
