package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CrossOriginMiddleware() gin.HandlerFunc {
	protection := http.NewCrossOriginProtection()

	return func(c *gin.Context) {
		if err := protection.Check(c.Request); err != nil {
			Fail(c, ErrCrossOrigin.Wrap(err))
			c.Abort()
			return
		}
		c.Next()
	}
}
