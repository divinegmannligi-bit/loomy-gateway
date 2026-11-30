package loomy

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// rfc3986Escape mirrors JS encodeURIComponent + escaping !'()* used by iFlytek account service.
func rfc3986Escape(value string) string {
	// url.QueryEscape escapes spaces as '+', whereas we need '%20' and unescaped -_.~
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func ContentMD5(body string) string {
	if body == "" {
		return ""
	}
	sum := md5.Sum([]byte(body))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func escapedPath(path string) string {
	p := path
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if len(p) > 1 && strings.HasSuffix(p, "/") {
		p = strings.TrimRight(p, "/")
	}
	segs := strings.Split(p, "/")
	for i, s := range segs {
		if s != "" {
			segs[i] = rfc3986Escape(s)
		}
	}
	return strings.Join(segs, "/")
}

func escapedQuery(params url.Values) string {
	if len(params) == 0 {
		return ""
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		vals := params[k]
		if len(vals) == 0 {
			parts = append(parts, rfc3986Escape(k)+"=")
			continue
		}
		for _, v := range vals {
			parts = append(parts, rfc3986Escape(k)+"="+rfc3986Escape(v))
		}
	}
	return strings.Join(parts, "&")
}

func canonicalizedHeaders(headers map[string]string) (string, string) {
	picked := make(map[string]string)
	for k, v := range headers {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "x-") {
			picked[lk] = strings.TrimSpace(v)
		}
	}
	if len(picked) == 0 {
		return "", ""
	}
	keys := make([]string, 0, len(picked))
	for k := range picked {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, k+":"+picked[k])
	}
	return strings.Join(keys, ";"), strings.Join(lines, "\n")
}

// StringToSign builds the exact 9-line canonical string for iFlytek account service HMAC-SHA1.
func StringToSign(method, path string, query url.Values, body, contentType, date, nonce string, customHeaders map[string]string) string {
	if contentType == "" {
		contentType = "application/json"
	}
	signedHeaders, canonical := canonicalizedHeaders(customHeaders)
	lines := []string{
		strings.ToUpper(method),
		escapedPath(path),
		escapedQuery(query),
		ContentMD5(body),
		contentType,
		date,
		nonce,
		signedHeaders,
		canonical,
	}
	return strings.Join(lines, "\n")
}

// Sign computes base64(HMAC-SHA1(secret, stringToSign)).
func Sign(secret, method, path string, query url.Values, body, contentType, date, nonce string, customHeaders map[string]string) string {
	sts := StringToSign(method, path, query, body, contentType, date, nonce, customHeaders)
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(sts))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// BuildAccountHeaders generates all signed HTTP headers for one account-service call.
func BuildAccountHeaders(accessKeyID, accessKeySecret, method, path, body string, query url.Values, customHeaders map[string]string, now time.Time) map[string]string {
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	date := now.Format("Mon, 02 Jan 2006 15:04:05") + " GMT"
	nonce := uuid.NewString()
	contentType := "application/json"
	sig := Sign(accessKeySecret, method, path, query, body, contentType, date, nonce, customHeaders)

	headers := map[string]string{
		"Authorization": fmt.Sprintf("account %s:%s", accessKeyID, sig),
		"Date":          date,
		"Nonce":         nonce,
		"Content-Type":  contentType,
	}
	if md5Val := ContentMD5(body); md5Val != "" {
		headers["Content-MD5"] = md5Val
	}
	for k, v := range customHeaders {
		headers[k] = v
	}
	return headers
}
