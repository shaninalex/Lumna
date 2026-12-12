package httpx

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
)

func AuthMiddleware(verifier contract.Verifier[actor.Actor], cookies CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ReadSessionCookie(c, cookies)

		a, err := verifier.Verify(c.Request.Context(), token)
		if err != nil {
			Fail(c, err)
			c.Abort()
			return
		}

		c.Request = c.Request.WithContext(actor.With(c.Request.Context(), a))
		c.Next()
	}
}
