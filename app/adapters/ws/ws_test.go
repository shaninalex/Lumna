package ws_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gitlab.com/shaninalex/lumna/app/adapters/api"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/adapters/ws"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestCheckOrigin(t *testing.T) {
	up := ws.NewUpgrader(ws.Config{
		AllowedOrigins: []string{"https://app.example.com"},
		SecureCookies:  false,
	})

	tests := []struct {
		name   string
		host   string
		origin string
		want   bool
	}{
		{"missing origin rejected", "localhost:8000", "", false},
		{"same origin allowed", "localhost:8000", "http://localhost:8000", true},
		{"allowlisted origin allowed", "localhost:8000", "https://app.example.com", true},
		{"cross origin rejected", "localhost:8000", "https://evil.example.com", false},
		{"invalid origin rejected", "localhost:8000", "not a url", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "http://"+tc.host+"/ws", nil)
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := up.CheckOrigin(req); got != tc.want {
				t.Errorf("CheckOrigin(%q) = %v, want %v", tc.origin, got, tc.want)
			}
		})
	}
}

func TestWebsocketDisconnectsOnSessionRevoke(t *testing.T) {
	app := test.NewInstance(t)
	gin.SetMode(gin.TestMode)
	router := gin.New()

	api.RegisterApiRoutes(
		test.Resolve(app.Core),
		app.Bridges.SessionVerifier,
		api.Config{SecureCookies: false},
		router,
		app.Bridges.PasswordVerifier,
	)
	ws.RegisterWebsocketRoute(app.Realtime, app.Bridges.SessionVerifier, ws.Config{SecureCookies: false}, router)

	ts := httptest.NewServer(router)
	defer ts.Close()

	res, err := http.Post(ts.URL+"/api/v1/auth/login", "application/json", strings.NewReader(`{"email":"test@test.com","password":"password"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", res.StatusCode)
	}

	var sessionCookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == httpx.CookieSessionDev {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatal("missing session cookie")
	}

	u, _ := url.Parse(ts.URL)
	wsURL := "ws://" + u.Host + "/ws"

	badHdr := http.Header{}
	badHdr.Set("Origin", "https://evil.example.com")
	badHdr.Set("Cookie", sessionCookie.Name+"="+sessionCookie.Value)
	if _, resp, err := websocket.DefaultDialer.Dial(wsURL, badHdr); err == nil {
		t.Fatal("expected cross-origin websocket dial to fail")
	} else if resp != nil && resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin status = %d, want 403", resp.StatusCode)
	}

	hdr := http.Header{}
	hdr.Set("Origin", ts.URL)
	hdr.Set("Cookie", sessionCookie.Name+"="+sessionCookie.Value)
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, hdr)
	if err != nil {
		t.Fatalf("same-origin ws dial failed: %v", err)
	}
	defer conn.Close()

	logoutReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/logout", nil)
	logoutReq.AddCookie(sessionCookie)
	logoutRes, err := http.DefaultClient.Do(logoutReq)
	if err != nil {
		t.Fatal(err)
	}
	defer logoutRes.Body.Close()

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("expected websocket to close immediately after logout")
	}
}
