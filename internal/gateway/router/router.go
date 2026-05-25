// Package router owns Gin engine construction and route registration.
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ycf-0424/sy/internal/gateway/client"
	"github.com/ycf-0424/sy/pkg/config"
	"github.com/ycf-0424/sy/pkg/middleware"
)

// New builds the gateway Gin engine with configured middleware and versioned API routes.
func New(clients *client.Clients, log *zap.Logger, middlewareCfg config.MiddlewareConfig) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(
		middleware.CORS(middlewareCfg.CORS),
		middleware.RequestID(),
		middleware.RequestLogger(log),
		gin.Recovery(),
	)
	r.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	registerHealthRoutes(r)
	registerAPIRoutes(r, clients, log, middlewareCfg)
	return r
}
