package session

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
)

func Register(resolve core.Resolve, cookies httpx.CookieConfig, router *gin.RouterGroup) {
	router.GET("", handleSessionList(resolve))
	router.POST("/:id/revoke", handleSessionRevoke(resolve, cookies))
	router.POST("/revoke-others", handleSessionRevokeOthers(resolve))
}

func handleSessionList(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessions, err := contract.AskSessionsList(c.Request.Context(), resolve(), contract.SessionsList{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		dtos := make([]sessionDTO, 0, len(sessions))
		for _, s := range sessions {
			dtos = append(dtos, toSessionDTO(s))
		}
		httpx.Success(c, dtos)
	}
}

func handleSessionRevoke(resolve core.Resolve, cookies httpx.CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := httpx.GetParamInt(c, "id")
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		revoked, err := contract.ExecRevokeSession(c.Request.Context(), resolve(), contract.RevokeSession{
			SessionID: sessionID,
		})
		if err != nil {
			httpx.Fail(c, err)
			return
		}

		if revoked.IsCurrent {
			httpx.ClearSession(c, cookies)
		}
		httpx.Success(c, toSessionDTO(revoked))
	}
}

func handleSessionRevokeOthers(resolve core.Resolve) gin.HandlerFunc {
	return func(c *gin.Context) {
		count, err := contract.ExecRevokeOtherSessions(c.Request.Context(), resolve(), contract.RevokeOtherSessions{})
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.Success(c, map[string]int{"revoked": count})
	}
}
