package httpx

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	CookieSessionProd = "__Host-lumna_session"
	CookieSessionDev  = "lumna_session"
)

type CookieConfig struct {
	Secure bool
}

func SessionCookieName(cfg CookieConfig) string {
	if cfg.Secure {
		return CookieSessionProd
	}
	return CookieSessionDev
}

func ReadSessionCookie(c *gin.Context, cfg CookieConfig) string {
	token, _ := c.Cookie(SessionCookieName(cfg))
	return token
}

func SetSession(c *gin.Context, cfg CookieConfig, token string, ttl time.Duration) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName(cfg), token, int(ttl.Seconds()), "/", "", cfg.Secure, true)
}

func ClearSession(c *gin.Context, cfg CookieConfig) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName(cfg), "", -1, "/", "", cfg.Secure, true)
}
