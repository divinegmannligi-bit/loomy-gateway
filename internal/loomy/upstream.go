package loomy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type UpstreamError struct {
	Message string
	Status  int
}

func (e *UpstreamError) Error() string { return e.Message }

type QuotaInfo struct {
	Balance      *int64
	DailyBalance *int64
	Available    *int64
}

type PointsLedger struct {
	Balance          *int64           `json:"balance"`
	DailyBalance     *int64           `json:"daily_balance"`
	AvailableBalance *int64           `json:"available_balance"`
	Records          []map[string]any `json:"records"`
}

type UsageStats struct {
	PromptTokens     int64
	CompletionTokens int64
	ReasoningTokens  int64
	PointsConsumed   int64
}

type ModelGateway struct {
	BaseURL      string
	LoomyVersion string
	Timeout      time.Duration
	ProxyURL     string

	mu            sync.RWMutex
	transportPool map[string]*http.Transport
}

func NewModelGateway(baseURL, version string, timeoutSec int, proxyURL string) *ModelGateway {
	if baseURL == "" {
		baseURL = DefaultModelBase
	}
	if version == "" {
		version = DefaultLoomyVersion
	}
	if timeoutSec <= 0 {
		timeoutSec = 1200
	}
	return &ModelGateway{
		BaseURL:       strings.TrimRight(baseURL, "/"),
		LoomyVersion:  version,
		Timeout:       time.Duration(timeoutSec) * time.Second,
		ProxyURL:      strings.TrimSpace(proxyURL),
		transportPool: make(map[string]*http.Transport),
	}
}

func (g *ModelGateway) transportFor(proxyOverride string) *http.Transport {
	p := strings.TrimSpace(proxyOverride)
	if p == "" {
		p = g.ProxyURL
	}
	g.mu.RLock()
	tr, ok := g.transportPool[p]
	g.mu.RUnlock()
	if ok {
		return tr
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if tr, ok = g.transportPool[p]; ok {
		return tr
	}
	nt := http.DefaultTransport.(*http.Transport).Clone()
	nt.MaxIdleConns = 128
	nt.MaxIdleConnsPerHost = 64
	nt.IdleConnTimeout = 90 * time.Second
	if p != "" {
		if u, err := url.Parse(p); err == nil {
			nt.Proxy = http.ProxyURL(u)
		}
	} else {
		nt.Proxy = nil
	}
	g.transportPool[p] = nt
	return nt
}

func BuildModelHeaders(session, version string, extra map[string]string) http.Header {
	h := make(http.Header)
	traceID := strings.ReplaceAll(uuid.NewString(), "-", "")
	spanID := strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	h.Set("Accept", "application/json")
	h.Set("Content-Type", "application/json")
	h.Set("Authorization", "Bearer "+session)
	h.Set("token", session)
	h.Set("traceparent", fmt.Sprintf("00-%s-%s-01", traceID, spanID))
	if version != "" {
		h.Set("loomy-version", version)
	}
	for k, v := range extra {
		if v != "" {
			h.Set(k, v)
		}
	}
	return h
}

func (g *ModelGateway) url(suffix string) string {
	return g.BaseURL + "/" + strings.TrimLeft(suffix, "/")
}

func (g *ModelGateway) Models(ctx context.Context, session string, proxyOverride ...string) ([]map[string]any, error) {
	p := firstStr(proxyOverride)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.url("models"), nil)
	if err != nil {
		return nil, err
	}
	req.Header = BuildModelHeaders(session, g.LoomyVersion, nil)

	c := &http.Client{Transport: g.transportFor(p), Timeout: 30 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, &UpstreamError{
			Message: fmt.Sprintf("/models HTTP %d: %s", resp.StatusCode, truncateStr(string(data), 200)),
			Status:  resp.StatusCode,
		}
	}
	var payload struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	return payload.Data, nil
}

func (g *ModelGateway) PointsRecords(ctx context.Context, session string, pageSize int, proxyOverride ...string) (*PointsLedger, error) {
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	p := firstStr(proxyOverride)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.url(fmt.Sprintf("points/records?record_type=all&page_no=1&page_size=%d", pageSize)), nil)
	if err != nil {
		return nil, err
	}
	req.Header = BuildModelHeaders(session, g.LoomyVersion, nil)

	c := &http.Client{Transport: g.transportFor(p), Timeout: 25 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, &UpstreamError{
			Message: fmt.Sprintf("/points/records HTTP %d", resp.StatusCode),
			Status:  resp.StatusCode,
		}
	}
	var payload struct {
		Data struct {
			Balance          *float64         `json:"balance"`
			DailyBalance     *float64         `json:"dailyBalance"`
			AvailableBalance *float64         `json:"availableBalance"`
			List             []map[string]any `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	recs := payload.Data.List
	if recs == nil {
		recs = []map[string]any{}
	}
	return &PointsLedger{
		Balance:          floatPtrToInt64Ptr(payload.Data.Balance),
		DailyBalance:     floatPtrToInt64Ptr(payload.Data.DailyBalance),
		AvailableBalance: floatPtrToInt64Ptr(payload.Data.AvailableBalance),
		Records:          recs,
	}, nil
}

func (g *ModelGateway) Quota(ctx context.Context, session string, proxyOverride ...string) (*QuotaInfo, error) {
	ledger, err := g.PointsRecords(ctx, session, 1, proxyOverride...)
	if err != nil {
		return nil, err
	}
	return &QuotaInfo{
		Balance:      ledger.Balance,
		DailyBalance: ledger.DailyBalance,
		Available:    ledger.AvailableBalance,
	}, nil
}

func (g *ModelGateway) Call(ctx context.Context, session, method, suffix string, body []byte, extra map[string]string, proxyOverride ...string) (int, http.Header, []byte, error) {
	if method == "" {
		method = http.MethodPost
	}
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, g.url(suffix), reader)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header = BuildModelHeaders(session, g.LoomyVersion, extra)

	client := &http.Client{Transport: g.transportFor(firstStr(proxyOverride)), Timeout: g.Timeout}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, resp.Header, nil, err
	}
	return resp.StatusCode, resp.Header, data, nil
}

func (g *ModelGateway) OpenStream(ctx context.Context, session, suffix string, body []byte, extra map[string]string, proxyOverride ...string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.url(suffix), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header = BuildModelHeaders(session, g.LoomyVersion, extra)
	client := &http.Client{Transport: g.transportFor(firstStr(proxyOverride))}
	return client.Do(req)
}

func ExtractUsageFromMap(obj map[string]any) UsageStats {
	var out UsageStats
	if obj == nil {
		return out
	}
	usage, ok := obj["usage"].(map[string]any)
	if !ok || usage == nil {
		return out
	}
	out.PromptTokens = int64Field(usage, "prompt_tokens")
	out.CompletionTokens = int64Field(usage, "completion_tokens")
	out.PointsConsumed = int64Field(usage, "points_consumed")
	if details, ok := usage["completion_tokens_details"].(map[string]any); ok {
		out.ReasoningTokens = int64Field(details, "reasoning_tokens")
	}
	return out
}

func FoldSSEUsage(line []byte, sink *UsageStats) (hasContent bool) {
	trimmed := bytes.TrimSpace(line)
	if !bytes.HasPrefix(trimmed, []byte("data:")) {
		return false
	}
	chunk := bytes.TrimSpace(trimmed[5:])
	if len(chunk) == 0 || bytes.Equal(chunk, []byte("[DONE]")) {
		return false
	}
	var obj map[string]any
	if err := json.Unmarshal(chunk, &obj); err != nil {
		return false
	}
	u := ExtractUsageFromMap(obj)
	if u.PromptTokens > 0 {
		sink.PromptTokens = u.PromptTokens
	}
	if u.CompletionTokens > 0 {
		sink.CompletionTokens = u.CompletionTokens
	}
	if u.ReasoningTokens > 0 {
		sink.ReasoningTokens = u.ReasoningTokens
	}
	if u.PointsConsumed > 0 {
		sink.PointsConsumed = u.PointsConsumed
	}
	if choices, ok := obj["choices"].([]any); ok && len(choices) > 0 {
		if ch, ok := choices[0].(map[string]any); ok {
			if delta, ok := ch["delta"].(map[string]any); ok {
				if c, _ := delta["content"].(string); c != "" {
					return true
				}
				if r, _ := delta["reasoning_content"].(string); r != "" {
					return true
				}
				if tc, ok := delta["tool_calls"].([]any); ok && len(tc) > 0 {
					return true
				}
			}
		}
	}
	return false
}

func int64Field(m map[string]any, key string) int64 {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i
		}
		if f, err := n.Float64(); err == nil {
			return int64(f)
		}
	}
	return 0
}

func floatPtrToInt64Ptr(f *float64) *int64 {
	if f == nil {
		return nil
	}
	v := int64(*f)
	return &v
}

func truncateStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func firstStr(ss []string) string {
	if len(ss) > 0 {
		return ss[0]
	}
	return ""
}
