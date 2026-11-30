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
	"time"

	"github.com/google/uuid"
)

type Identity struct {
	DevID          string `json:"devid,omitempty"`
	UA             string `json:"ua,omitempty"`
	ModelID        string `json:"modelid,omitempty"`
	Version        string `json:"version,omitempty"`
	CampusDeviceID string `json:"campus_device_id,omitempty"`
	CreatedAt      int64  `json:"created_at,omitempty"`
}

func (id Identity) IsEmpty() bool {
	return id.DevID == "" && id.UA == "" && id.CampusDeviceID == ""
}

func NewIdentity(mode string) Identity {
	if mode == "client" {
		return Identity{
			DevID:     DeviceID,
			UA:        ClientUA,
			ModelID:   WebModelID,
			Version:   ClientVersion,
			CreatedAt: time.Now().Unix(),
		}
	}
	hex16 := strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	return Identity{
		DevID:          "web-" + hex16,
		UA:             ClientUA,
		ModelID:        WebModelID,
		Version:        ClientVersion,
		CampusDeviceID: CampusDeviceIDPrefix + uuid.NewString(),
		CreatedAt:      time.Now().Unix(),
	}
}

type AccountError struct {
	Message   string
	Code      string
	Retryable bool
}

func (e *AccountError) Error() string { return e.Message }

type LoginResult struct {
	Session string `json:"session"`
	UserID  string `json:"userid"`
	Phone   string `json:"phone"`
}

type AccountClient struct {
	BaseURL         string
	AppID           string
	AccessKeyID     string
	AccessKeySecret string
	IdentityMode    string
	ProxyURL        string
}

func NewAccountClient(baseURL, appID, akID, akSecret, identityMode, proxyURL string) *AccountClient {
	if baseURL == "" {
		baseURL = DefaultAccountBase
	}
	if appID == "" {
		appID = DefaultAccountAppID
	}
	if akID == "" {
		akID = DefaultAccessKeyID
	}
	if akSecret == "" {
		akSecret = DefaultAccessKeySecret
	}
	if identityMode == "" {
		identityMode = "per_account"
	}
	return &AccountClient{
		BaseURL:         strings.TrimRight(baseURL, "/"),
		AppID:           appID,
		AccessKeyID:     akID,
		AccessKeySecret: akSecret,
		IdentityMode:    identityMode,
		ProxyURL:        strings.TrimSpace(proxyURL),
	}
}

func buildHTTPClient(timeout time.Duration, proxyURL string) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if proxyURL != "" {
		if u, err := url.Parse(proxyURL); err == nil {
			tr.Proxy = http.ProxyURL(u)
		}
	} else {
		tr.Proxy = nil // direct connection by default (domestic endpoints)
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}
}

func (c *AccountClient) buildBase(ident Identity) map[string]string {
	if ident.IsEmpty() {
		ident = NewIdentity(c.IdentityMode)
	}
	devid := ident.DevID
	if devid == "" {
		devid = DeviceID
	}
	ua := ident.UA
	if ua == "" {
		ua = ClientUA
	}
	modelid := ident.ModelID
	if modelid == "" {
		modelid = WebModelID
	}
	ver := ident.Version
	if ver == "" {
		ver = ClientVersion
	}
	return map[string]string{
		"appid":   c.AppID,
		"modelid": modelid,
		"version": ver,
		"devid":   devid,
		"ua":      ua,
		"traceid": strings.ReplaceAll(uuid.NewString(), "-", ""),
	}
}

func (c *AccountClient) Call(ctx context.Context, path string, body map[string]any) (map[string]any, error) {
	bodyStr := ""
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyStr = string(b)
	}
	headers := BuildAccountHeaders(c.AccessKeyID, c.AccessKeySecret, http.MethodPost, path, bodyStr, nil, nil, time.Now().UTC())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, bytes.NewBufferString(bodyStr))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := buildHTTPClient(30*time.Second, c.ProxyURL)
	resp, err := client.Do(req)
	if err != nil {
		return nil, &AccountError{Message: fmt.Sprintf("account service unreachable: %v", err), Code: "NETWORK", Retryable: true}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))

	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		snippet := string(data)
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		return nil, &AccountError{
			Message:   fmt.Sprintf("account service returned HTTP %d: %s", resp.StatusCode, snippet),
			Code:      fmt.Sprintf("HTTP_%d", resp.StatusCode),
			Retryable: resp.StatusCode >= 500,
		}
	}

	code := stringField(payload, "code")
	if code == "" {
		code = stringField(payload, "errorCode")
	}
	if code != "" && code != "000000" {
		msg := stringField(payload, "desc")
		if msg == "" {
			msg = stringField(payload, "message")
		}
		if msg == "" {
			msg = code
		}
		return nil, &AccountError{
			Message:   fmt.Sprintf("%s failed: %s", path, msg),
			Code:      code,
			Retryable: code == "100001" || code == "100002",
		}
	}
	if resp.StatusCode >= 400 {
		msg := stringField(payload, "message")
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return nil, &AccountError{
			Message:   fmt.Sprintf("%s HTTP %d: %s", path, resp.StatusCode, msg),
			Code:      fmt.Sprintf("HTTP_%d", resp.StatusCode),
			Retryable: resp.StatusCode >= 500,
		}
	}
	return payload, nil
}

func (c *AccountClient) GetPublicKey(ctx context.Context, ident Identity) (string, string, error) {
	payload, err := c.Call(ctx, "/login/account/getPuKey", map[string]any{
		"base": c.buildBase(ident),
	})
	if err != nil {
		return "", "", err
	}
	data, _ := payload["data"].(map[string]any)
	pukey := stringField(data, "pukey")
	rcode := stringField(data, "rcode")
	if pukey == "" {
		return "", "", &AccountError{Message: "getPuKey returned no public key", Code: "NO_PUKEY"}
	}
	return pukey, rcode, nil
}

func (c *AccountClient) LoginByPassword(ctx context.Context, loginid, password string, ident Identity) (*LoginResult, error) {
	pukey, rcode, err := c.GetPublicKey(ctx, ident)
	if err != nil {
		return nil, err
	}
	encPwd, err := RSAEncryptPKCS1v15(pukey, password)
	if err != nil {
		return nil, &AccountError{Message: fmt.Sprintf("encrypt password failed: %v", err), Code: "RSA_ERR"}
	}
	payload, err := c.Call(ctx, "/login/account/byPwd", map[string]any{
		"base": c.buildBase(ident),
		"param": map[string]any{
			"loginid":  loginid,
			"password": encPwd,
			"rcode":    rcode,
			"type":     1,
			"expire":   SessionExpireSeconds,
		},
	})
	if err != nil {
		return nil, err
	}
	return extractSession(payload)
}

func (c *AccountClient) SendSMSCode(ctx context.Context, phone string, ident Identity) (string, error) {
	payload, err := c.Call(ctx, "/login/phone/sendMsgCode", map[string]any{
		"base": c.buildBase(ident),
		"param": map[string]any{
			"ccode":  "86",
			"phone":  phone,
			"expire": 300,
		},
	})
	if err != nil {
		return "", err
	}
	data, _ := payload["data"].(map[string]any)
	msgid := stringField(data, "msgid")
	if msgid == "" {
		msgid = stringField(payload, "msgid")
	}
	return msgid, nil
}

func (c *AccountClient) LoginBySMS(ctx context.Context, phone, code, msgid string, ident Identity) (*LoginResult, error) {
	payload, err := c.Call(ctx, "/login/phone/checkCode", map[string]any{
		"base": c.buildBase(ident),
		"param": map[string]any{
			"ccode":  "86",
			"phone":  phone,
			"mcode":  code,
			"msgid":  msgid,
			"expire": SessionExpireSeconds,
		},
	})
	if err != nil {
		return nil, err
	}
	return extractSession(payload)
}

func (c *AccountClient) QueryBaseInfo(ctx context.Context, session string, ident Identity) (map[string]any, error) {
	return c.Call(ctx, "/userinfo/query/baseInfo", map[string]any{
		"base":  c.buildBase(ident),
		"param": map[string]any{"session": session},
	})
}

func extractSession(payload map[string]any) (*LoginResult, error) {
	node := payload
	if d, ok := payload["data"].(map[string]any); ok {
		node = d
	}
	sess := stringField(node, "session")
	if sess == "" {
		return nil, &AccountError{Message: "login succeeded but returned no session", Code: "NO_SESSION"}
	}
	uid := stringField(node, "userid")
	if uid == "" {
		uid = stringField(node, "userId")
	}
	phone := stringField(node, "phone")
	if phone == "" {
		phone = stringField(node, "loginid")
	}
	return &LoginResult{
		Session: sess,
		UserID:  uid,
		Phone:   phone,
	}, nil
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%.0f", t)
	default:
		return fmt.Sprint(t)
	}
}
