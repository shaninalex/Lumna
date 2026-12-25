package auth

import (
	"strings"

	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
)

func Register(resolve core.Resolve, cookies httpx.CookieConfig, router *gin.RouterGroup, rateLimit gin.HandlerFunc) {
	router.POST("/login", rateLimit, HandleLogin(resolve, cookies))
	router.POST("/logout", handleLogout(resolve, cookies))
}

func RegisterPrivate(resolve core.Resolve, cookies httpx.CookieConfig, router *gin.RouterGroup, rateLimit gin.HandlerFunc) {
	router.POST("/sudo", rateLimit, handleSudo(resolve, cookies))
}

func HandleLogin(resolve core.Resolve, cookies httpx.CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := httpx.BindPayload(c, passwordLoginDTO{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		session, err := contract.ExecEmailLogin(c.Request.Context(), resolve(), contract.EmailLogin{
			Email:        strings.ToLower(data.Email),
			Password:     secure.Secret(data.Password),
			IP:           c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			CurrentToken: secure.Secret(httpx.ReadSessionCookie(c, cookies)),
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		httpx.SetSession(c, cookies, session.Token.Reveal(), session.Duration)
		httpx.Success(c, nil, "Login successful")
	}
}

func handleLogout(resolve core.Resolve, cookies httpx.CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := httpx.ReadSessionCookie(c, cookies)

		if _, err := contract.ExecLogout(c.Request.Context(), resolve(), contract.Logout{
			SessionToken: secure.Secret(token),
		}); err != nil {
			httpx.Fail(c, err)
			return
		}

		httpx.ClearSession(c, cookies)
		httpx.Success(c, nil, "Logged out")
	}
}

func handleSudo(resolve core.Resolve, cookies httpx.CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		data, err := httpx.BindPayload(c, sudoDTO{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		session, err := contract.ExecElevateSession(c.Request.Context(), resolve(), contract.ElevateSession{
			Password:  secure.Secret(data.Password),
			IP:        c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		httpx.SetSession(c, cookies, session.Token.Reveal(), session.Duration)
		httpx.Success(c, map[string]any{"sudo_until": session.SudoUntil}, "Session elevated")
	}
}
