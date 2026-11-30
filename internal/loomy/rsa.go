package loomy

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"strings"
)

// RSAEncryptPKCS1v15 encrypts plaintext with a base64-encoded DER SubjectPublicKeyInfo RSA key.
func RSAEncryptPKCS1v15(pubkeyDerB64, plaintext string) (string, error) {
	clean := strings.TrimSpace(pubkeyDerB64)
	if pad := len(clean) % 4; pad != 0 {
		clean += strings.Repeat("=", 4-pad)
	}
	der, err := base64.StdEncoding.DecodeString(clean)
	if err != nil {
		return "", fmt.Errorf("decode RSA public key base64: %w", err)
	}
	pubAny, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return "", fmt.Errorf("parse DER SubjectPublicKeyInfo: %w", err)
	}
	rsaPub, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("public key is not RSA")
	}
	ct, err := rsa.EncryptPKCS1v15(rand.Reader, rsaPub, []byte(plaintext))
	if err != nil {
		return "", fmt.Errorf("RSA PKCS1v15 encrypt: %w", err)
	}
	return base64.StdEncoding.EncodeToString(ct), nil
}
