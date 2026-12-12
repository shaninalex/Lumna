package infra_test

import (
	"strings"
	"testing"

	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/infra"
	"golang.org/x/crypto/bcrypt"
)

func TestHasherArgon2id(t *testing.T) {
	h := infra.NewHasher()

	for _, plain := range []string{"password", strings.Repeat("p", 100), strings.Repeat("z", 128)} {
		hash, err := h.Hash(plain)
		if err != nil {
			t.Fatalf("Hash(len=%d) unexpected error: %v", len(plain), err)
		}
		if !strings.HasPrefix(hash, "$argon2id$v=19$") {
			t.Fatalf("expected argon2id PHC hash, got %q", hash)
		}
		if err := h.Verify(hash, plain); err != nil {
			t.Fatalf("Verify(len=%d) failed: %v", len(plain), err)
		}
		if err := h.Verify(hash, plain+"x"); err == nil {
			t.Fatalf("Verify(len=%d) unexpectedly succeeded for wrong password", len(plain))
		}
	}
}

func TestHasherVerifiesLegacyBcrypt(t *testing.T) {
	h := infra.NewHasher()

	legacy, err := bcrypt.GenerateFromPassword([]byte("legacy-pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}

	if err := h.Verify(string(legacy), "legacy-pass"); err != nil {
		t.Fatalf("Verify legacy bcrypt failed: %v", err)
	}
	if err := h.Verify(string(legacy), "wrong-pass"); err == nil {
		t.Fatal("Verify legacy bcrypt unexpectedly succeeded for wrong password")
	}
}

func TestHasherRejectsOverMaxLengthOnVerify(t *testing.T) {
	h := infra.NewHasher()

	hash, err := h.Hash("valid-password")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if err := h.Verify(hash, strings.Repeat("a", 129)); err == nil {
		t.Fatal("expected Verify to reject >128 byte password")
	}
}
