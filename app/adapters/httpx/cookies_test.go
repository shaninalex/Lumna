package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
)

func sessionCookies(t *testing.T, cfg httpx.CookieConfig, clear bool) map[string]*http.Cookie {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	if clear {
		httpx.ClearSession(c, cfg)
	} else {
		httpx.SetSession(c, cfg, "lmn_ses_test", time.Hour)
	}

	cookies := map[string]*http.Cookie{}
	for _, ck := range w.Result().Cookies() {
		cookies[ck.Name] = ck
	}
	return cookies
}

func TestSessionCookieAttributes(t *testing.T) {
	tests := []struct {
		name     string
		cfg      httpx.CookieConfig
		wantName string
	}{
		{
			name:     "production over https uses __Host- prefix",
			cfg:      httpx.CookieConfig{Secure: true},
			wantName: httpx.CookieSessionProd,
		},
		{
			name:     "local development over http",
			cfg:      httpx.CookieConfig{Secure: false},
			wantName: httpx.CookieSessionDev,
		},
	}

	for _, tt := range tests {
		for _, clear := range []bool{false, true} {
			t.Run(tt.name, func(t *testing.T) {
				cookies := sessionCookies(t, tt.cfg, clear)
				if len(cookies) != 1 {
					t.Fatalf("cookie count = %d, want 1 (%v)", len(cookies), cookies)
				}
				ck := cookies[tt.wantName]
				if ck == nil {
					t.Fatalf("missing cookie %q in %v", tt.wantName, cookies)
				}
				if ck.SameSite != http.SameSiteLaxMode {
					t.Errorf("SameSite = %v, want %v", ck.SameSite, http.SameSiteLaxMode)
				}
				if !ck.HttpOnly {
					t.Errorf("HttpOnly = false, want true")
				}
				if ck.Path != "/" {
					t.Errorf("Path = %q, want /", ck.Path)
				}
				if ck.Secure != tt.cfg.Secure {
					t.Errorf("Secure = %v, want %v", ck.Secure, tt.cfg.Secure)
				}
				if clear && ck.MaxAge >= 0 {
					t.Errorf("MaxAge on clear = %d, want < 0", ck.MaxAge)
				}
			})
		}
	}
}
