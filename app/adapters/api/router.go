package api

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/auth"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/board"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/column"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/meta"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/project"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/session"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/task"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/user"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/workspace"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/actor"
	authc "gitlab.com/shaninalex/lumna/app/modules/auth/contract"
)

type BuildInfo = meta.BuildInfo

type Config struct {
	SecureCookies bool
	AuthRateLimit httpx.RateLimitConfig
	Build         BuildInfo
}

func RegisterApiRoutes(resolve core.Resolve, verifier authc.Verifier[actor.Actor], cfg Config, router *gin.Engine) {
	cookies := httpx.CookieConfig{Secure: cfg.SecureCookies}
	authLimit := httpx.NewRateLimiter(cfg.AuthRateLimit).Middleware()

	public := router.Group("/api/v1")
	meta.Register(cfg.Build, public.Group("meta"))
	auth.Register(resolve, cookies, public.Group("auth"), authLimit)

	private := router.Group("/api/v1")
	private.Use(httpx.AuthMiddleware(verifier, cookies))

	auth.RegisterPrivate(resolve, cookies, private.Group("auth"), authLimit)
	user.Register(resolve, private.Group("user"), cookies, authLimit)
	workspace.Register(resolve, private.Group("workspaces"))
	project.Register(resolve, private.Group("projects"))
	board.Register(resolve, private.Group("boards"))
	column.Register(resolve, private.Group("columns"))
	task.Register(resolve, private.Group("tasks"))
	session.Register(resolve, cookies, private.Group("sessions"))
}
