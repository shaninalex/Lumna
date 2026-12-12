package ws

import (
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core/actor"
	authc "gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/platform/realtime"
)

const (
	writeWait = 1 * time.Second
)

type Feed interface {
	Attach(identityID, sessionID int) (*realtime.Subscriber, func())
}

type Config struct {
	AllowedOrigins []string
	SecureCookies  bool
}

func NewUpgrader(cfg Config) websocket.Upgrader {
	allowed := make(map[string]struct{}, len(cfg.AllowedOrigins))
	for _, raw := range cfg.AllowedOrigins {
		if norm := normalizeOrigin(raw); norm != "" {
			allowed[norm] = struct{}{}
		}
	}

	return websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return false
			}
			u, err := url.Parse(origin)
			if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
				return false
			}
			if cfg.SecureCookies && u.Scheme != "https" {
				return false
			}
			if _, ok := allowed[strings.ToLower(u.Scheme+"://"+u.Host)]; ok {
				return true
			}
			return strings.EqualFold(u.Host, r.Host)
		},
	}
}

func normalizeOrigin(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func RegisterWebsocketRoute(feed Feed, verifier authc.Verifier[actor.Actor], cfg Config, router *gin.Engine) {
	cookies := httpx.CookieConfig{Secure: cfg.SecureCookies}
	up := NewUpgrader(cfg)

	private := router.Group("")
	private.Use(httpx.AuthMiddleware(verifier, cookies))
	private.GET("/ws", handle(feed, up))
}

func handle(feed Feed, up websocket.Upgrader) gin.HandlerFunc {
	return func(c *gin.Context) {
		a, _ := actor.From(c.Request.Context())
		conn, err := up.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Printf("Upgrade error: %v", err)
			return
		}
		sub, detach := feed.Attach(a.IdentityID, a.SessionID)
		defer detach()

		go readPump(conn)
		writePump(conn, sub.C())
	}
}

func readPump(conn *websocket.Conn) {
	defer conn.Close()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func writePump(conn *websocket.Conn, in <-chan realtime.Envelope) {
	ping := time.NewTicker(30 * time.Second)

	defer ping.Stop()
	defer conn.Close()

	for {
		select {
		case e, ok := <-in:
			if !ok {
				_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
				_ = conn.WriteMessage(
					websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "session revoked"),
				)
				return
			}
			dto, ok := encode(e)
			if !ok {
				continue
			}
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteJSON(dto); err != nil {
				return
			}
		case <-ping.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, []byte("ping")); err != nil {
				return
			}
		}
	}
}
