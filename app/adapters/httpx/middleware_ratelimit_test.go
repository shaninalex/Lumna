package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

func TestRateLimiterMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	clk := clock.NewMock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	limiter := httpx.NewRateLimiter(httpx.RateLimitConfig{
		Burst:  3,
		Window: time.Minute,
		Clock:  clk,
	})

	router := gin.New()
	router.POST("/login", limiter.Middleware(), func(c *gin.Context) {
		httpx.Success(c, nil, "ok")
	})

	doReq := func(ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = ip + ":12345"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// First 3 requests succeed within burst.
	for i := range 3 {
		rec := doReq("10.0.0.1")
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d: status = %d, want 200", i+1, rec.Code)
		}
	}

	// 4th request from same IP returns 429 RATE_LIMITED with Retry-After.
	rec := doReq("10.0.0.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("4th request: status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}
	if !strings.Contains(rec.Body.String(), `"code":"RATE_LIMITED"`) {
		t.Fatalf("expected RATE_LIMITED error code, got %s", rec.Body.String())
	}

	// Different IP is unaffected.
	if other := doReq("10.0.0.2"); other.Code != http.StatusOK {
		t.Fatalf("other IP: status = %d, want 200", other.Code)
	}

	// Advancing clock by 20s refills 1 token (3 per 60s = 1 per 20s).
	clk.Advance(20 * time.Second)
	if afterRefill := doReq("10.0.0.1"); afterRefill.Code != http.StatusOK {
		t.Fatalf("after refill: status = %d, want 200", afterRefill.Code)
	}
}
