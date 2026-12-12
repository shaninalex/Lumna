package secure

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
)

func NewOpaque() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func NewPrefixedOpaque(prefix string) (string, error) {
	raw, err := NewOpaque()
	if err != nil {
		return "", err
	}
	return prefix + raw, nil
}

func HashOpaque(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func HMACOpaque(key []byte, plain string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(plain))
	return hex.EncodeToString(mac.Sum(nil))
}

func DeriveKey(secret []byte, purpose string) ([]byte, error) {
	if len(secret) == 0 {
		return nil, errors.New("secure: empty secret")
	}
	if purpose == "" {
		return nil, errors.New("secure: empty key purpose")
	}
	return hkdf.Key(sha256.New, secret, nil, purpose, 32)
}
