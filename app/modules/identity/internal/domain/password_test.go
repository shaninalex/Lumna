package domain_test

import (
	"errors"
	"strings"
	"testing"

	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		pwd     string
		wantErr error
	}{
		{"empty", "", domain.ErrPasswordTooShort},
		{"too short", "1234567", domain.ErrPasswordTooShort},
		{"exact minimum", "password", nil},
		{"long passphrase 100 chars", strings.Repeat("a", 100), nil},
		{"exact maximum", strings.Repeat("a", domain.MaxPasswordLength), nil},
		{"too long", strings.Repeat("a", domain.MaxPasswordLength+1), domain.ErrPasswordTooLong},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := domain.ValidatePassword(secure.Secret(tc.pwd))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ValidatePassword(%q) = %v, want %v", tc.name, err, tc.wantErr)
			}
		})
	}
}
