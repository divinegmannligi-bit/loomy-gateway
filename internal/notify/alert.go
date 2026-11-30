package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"loomy-gateway/internal/db"
)

type Alerter struct {
	mu       sync.Mutex
	lastSent map[string]time.Time
	client   *http.Client
}

func NewAlerter() *Alerter {
	return &Alerter{
		lastSent: make(map[string]time.Time),
		client:   &http.Client{Timeout: 12 * time.Second},
	}
}

// Notify fires webhook and/or Telegram alert with cooldown deduplication.
func (a *Alerter) Notify(st db.RuntimeSettings, dedupeKey, title, body string) {
	if !st.AlertEnabled {
		return
	}
	if st.AlertWebhookURL == "" && (st.AlertTelegramBotToken == "" || st.AlertTelegramChatID == "") {
		return
	}
	cooldown := time.Duration(st.AlertCooldownMinutes) * time.Minute
	if cooldown < time.Minute {
		cooldown = 30 * time.Minute
	}

	a.mu.Lock()
	if prev, ok := a.lastSent[dedupeKey]; ok && time.Since(prev) < cooldown {
		a.mu.Unlock()
		return
	}
	a.lastSent[dedupeKey] = time.Now()
	a.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = a.sendNow(ctx, st, title, body)
	}()
}

// SendTest sends an immediate test alert without cooldown checks and reports any delivery error.
func (a *Alerter) SendTest(ctx context.Context, st db.RuntimeSettings) error {
	if st.AlertWebhookURL == "" && (st.AlertTelegramBotToken == "" || st.AlertTelegramChatID == "") {
		return errors.New("请先填写 Webhook URL 或 Telegram Bot Token + Chat ID")
	}
	return a.sendNow(ctx, st, "Loomy Gateway 测试告警", fmt.Sprintf("告警通道配置正常，测试时间：%s", time.Now().Format("2006-01-02 15:04:05")))
}

func (a *Alerter) sendNow(ctx context.Context, st db.RuntimeSettings, title, body string) error {
	var errs []string
	text := fmt.Sprintf("[%s]\n%s", title, body)

	if u := strings.TrimSpace(st.AlertWebhookURL); u != "" {
		// Compatible with generic JSON webhooks, Feishu/Lark, DingTalk, WeCom, Discord
		payload := map[string]any{
			"title":    title,
			"message":  body,
			"text":     text,
			"content":  text,
			"msg_type": "text",
			"msgtype":  "text",
			"timestamp": time.Now().Unix(),
		}
		if strings.Contains(u, "feishu") || strings.Contains(u, "larksuite") {
			payload = map[string]any{"msg_type": "text", "content": map[string]string{"text": text}}
		} else if strings.Contains(u, "dingtalk") || strings.Contains(u, "qyapi.weixin.qq.com") {
			payload = map[string]any{"msgtype": "text", "text": map[string]string{"content": text}}
		} else if strings.Contains(u, "discord.com") {
			payload = map[string]any{"content": "**" + title + "**\n" + body}
		}
		if err := a.postJSON(ctx, u, payload); err != nil {
			errs = append(errs, "Webhook: "+err.Error())
		}
	}

	if st.AlertTelegramBotToken != "" && st.AlertTelegramChatID != "" {
		tgURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", strings.TrimSpace(st.AlertTelegramBotToken))
		payload := map[string]any{
			"chat_id": strings.TrimSpace(st.AlertTelegramChatID),
			"text":    text,
		}
		if err := a.postJSON(ctx, tgURL, payload); err != nil {
			errs = append(errs, "Telegram: "+err.Error())
		}
	}

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func (a *Alerter) postJSON(ctx context.Context, targetURL string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return nil
}
