package secure_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"gitlab.com/shaninalex/lumna/app/core/secure"
)

func TestNewOpaque(t *testing.T) {
	first, err := secure.NewOpaque()
	if err != nil {
		t.Fatalf("NewOpaque() error = %v", err)
	}
	second, err := secure.NewOpaque()
	if err != nil {
		t.Fatalf("NewOpaque() error = %v", err)
	}
	if first == second {
		t.Fatal("NewOpaque() returned the same token twice")
	}

	raw, err := base64.RawURLEncoding.DecodeString(first)
	if err != nil {
		t.Fatalf("token is not raw URL-safe base64: %v", err)
	}
	if len(raw) != 32 {
		t.Errorf("decoded length = %d, want 32", len(raw))
	}
}

func TestNewPrefixedOpaque(t *testing.T) {
	tok, err := secure.NewPrefixedOpaque("lmn_ses_")
	if err != nil {
		t.Fatalf("NewPrefixedOpaque() error = %v", err)
	}
	if !strings.HasPrefix(tok, "lmn_ses_") {
		t.Fatalf("token %q missing prefix", tok)
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(tok, "lmn_ses_"))
	if err != nil {
		t.Fatalf("payload is not raw URL-safe base64: %v", err)
	}
	if len(raw) != 32 {
		t.Errorf("decoded length = %d, want 32", len(raw))
	}
}

func TestHashOpaque(t *testing.T) {
	sum := sha256.Sum256([]byte("plain"))
	want := hex.EncodeToString(sum[:])

	if got := secure.HashOpaque("plain"); got != want {
		t.Errorf("HashOpaque() = %q, want %q", got, want)
	}
	if secure.HashOpaque("a") == secure.HashOpaque("b") {
		t.Error("HashOpaque() collides on different inputs")
	}
}

func TestDeriveKeyAndHMACOpaque(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	k1, err := secure.DeriveKey(secret, "session-hmac")
	if err != nil {
		t.Fatalf("DeriveKey() error = %v", err)
	}
	if len(k1) != 32 {
		t.Fatalf("derived key length = %d, want 32", len(k1))
	}

	k2, err := secure.DeriveKey(secret, "other-purpose")
	if err != nil {
		t.Fatalf("DeriveKey() error = %v", err)
	}
	if bytes.Equal(k1, k2) {
		t.Fatal("different purposes derived identical keys")
	}

	if _, err := secure.DeriveKey(nil, "session-hmac"); err == nil {
		t.Error("expected error on empty secret")
	}
	if _, err := secure.DeriveKey(secret, ""); err == nil {
		t.Error("expected error on empty purpose")
	}

	h1 := secure.HMACOpaque(k1, "lmn_ses_token")
	h2 := secure.HMACOpaque(k1, "lmn_ses_token")
	h3 := secure.HMACOpaque(k2, "lmn_ses_token")
	if h1 != h2 {
		t.Error("HMACOpaque() is not deterministic")
	}
	if h1 == h3 {
		t.Error("HMACOpaque() matched across different keys")
	}
	if len(h1) != 64 {
		t.Errorf("HMAC hex length = %d, want 64", len(h1))
	}
}
