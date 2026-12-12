package bootstrap_test

import (
	"path/filepath"
	"testing"

	"gitlab.com/shaninalex/lumna"
	"gitlab.com/shaninalex/lumna/app/bootstrap"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestProdConfigValidation(t *testing.T) {
	newCfg := func(secret string, secureCookies bool) test.MockConfig {
		cfg := test.NewMockConfig(map[string]any{
			"env":                  "prod",
			"secret_key":           secret,
			"serve.secure_cookies": secureCookies,
			"database.url":         filepath.Join(t.TempDir(), "lumna.db"),
		})
		return cfg
	}

	tests := []struct {
		name          string
		secret        string
		secureCookies bool
		wantErr       bool
	}{
		{"empty secret", "", true, true},
		{"short secret", "too-short", true, true},
		{"example secret", "a-string-secret-at-least-256-bits-long", true, true},
		{"insecure cookies in prod", "0123456789abcdef0123456789abcdef", false, true},
		{"valid prod config", "0123456789abcdef0123456789abcdef", true, false},
	}

	migrationsFS := lumna.StaticFS("resources/migrations")
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, err := bootstrap.New(newCfg(tc.secret, tc.secureCookies), bootstrap.Assets{Migrations: migrationsFS})
			if app != nil {
				defer app.Close(t.Context())
			}
			if (err != nil) != tc.wantErr {
				t.Errorf("bootstrap.New() err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
