package loomy

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"
)

func TestStringToSignAndSign(t *testing.T) {
	body := `{"base":{"appid":"GM3LOOMY"}}`
	sts := StringToSign(
		"post",
		"/login/account/getPuKey/",
		url.Values{},
		body,
		"application/json",
		"Sat, 26 Sep 2026 12:00:00 GMT",
		"11111111-2222-3333-4444-555555555555",
		nil,
	)
	lines := strings.Split(sts, "\n")
	if len(lines) != 9 {
		t.Fatalf("expected 9 lines in stringToSign, got %d: %q", len(lines), sts)
	}
	if lines[0] != "POST" || lines[1] != "/login/account/getPuKey" || lines[2] != "" {
		t.Fatalf("unexpected header lines: %#v", lines[:3])
	}
	if lines[7] != "" || lines[8] != "" {
		t.Fatalf("last two lines should be empty when no x-* headers: %#v", lines[7:])
	}

	// Verify RFC3986 extra escaping !'()*
	escaped := rfc3986Escape("a!b'c(d)e*f~g")
	if escaped != "a%21b%27c%28d%29e%2Af~g" {
		t.Fatalf("unexpected rfc3986 escape: %s", escaped)
	}

	sig := Sign(DefaultAccessKeySecret, "POST", "/login/account/getPuKey", nil, body, "application/json",
		"Sat, 26 Sep 2026 12:00:00 GMT", "11111111-2222-3333-4444-555555555555", nil)
	if sig == "" {
		t.Fatal("empty signature")
	}
}

func TestRSAEncryptPKCS1v15(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	b64 := strings.TrimRight(base64.StdEncoding.EncodeToString(der), "=")
	ctB64, err := RSAEncryptPKCS1v15(b64, "MySecretPass!123")
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	ct, err := base64.StdEncoding.DecodeString(ctB64)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := rsa.DecryptPKCS1v15(rand.Reader, priv, ct)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if string(plain) != "MySecretPass!123" {
		t.Fatalf("mismatch plaintext: %q", string(plain))
	}
}
