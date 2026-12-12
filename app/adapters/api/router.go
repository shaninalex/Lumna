package api

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/auth"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/board"
	"gitlab.com/shaninalex/lumna/app/adapters/api/handler/column"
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

type Config struct {
	SecureCookies bool
}

func RegisterApiRoutes(resolve core.Resolve, verifier authc.Verifier[actor.Actor], cfg Config, router *gin.Engine, pwdVerifier authc.PasswordVerifier) {
	cookies := httpx.CookieConfig{Secure: cfg.SecureCookies}

	public := router.Group("/api/v1")
	auth.Register(resolve, cookies, public.Group("auth"))

	private := router.Group("/api/v1")
	private.Use(httpx.AuthMiddleware(verifier, cookies))
	auth.RegisterPrivate(resolve, cookies, private.Group("auth"))
	user.Register(resolve, private.Group("user"), pwdVerifier, cookies)
	workspace.Register(resolve, private.Group("workspaces"))
	project.Register(resolve, private.Group("projects"))
	board.Register(resolve, private.Group("boards"))
	column.Register(resolve, private.Group("columns"))
	task.Register(resolve, private.Group("tasks"))
	session.Register(resolve, cookies, private.Group("sessions"))
}
