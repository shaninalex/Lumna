package meta

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
)

const cacheControlHeader = "public, max-age=300"

func Register(info BuildInfo, router *gin.RouterGroup) {
	router.GET("", handleGet(info))
}

func handleGet(info BuildInfo) gin.HandlerFunc {
	dto := metaDTO{
		Version:   info.Version,
		Commit:    info.Commit,
		BuildDate: info.BuildDate,
	}

	return func(c *gin.Context) {
		c.Header("Cache-Control", cacheControlHeader)
		httpx.Success(c, dto)
	}
}
