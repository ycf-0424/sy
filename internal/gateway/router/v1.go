package router

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ycf-0424/sy/internal/gateway/client"
	"github.com/ycf-0424/sy/internal/gateway/handler"
	"github.com/ycf-0424/sy/pkg/config"
)

// registerAPIRoutes creates the /api/v1 route namespace before delegating by business module.
func registerAPIRoutes(r *gin.Engine, clients *client.Clients, log *zap.Logger, middlewareCfg config.MiddlewareConfig) {
	api := r.Group("/api")
	v1 := api.Group("/v1")

	registerUserRoutes(v1, handler.NewUserHandler(clients.User, middlewareCfg.JWT, log), middlewareCfg.JWT)
	registerNoteRoutes(v1, handler.NewNoteHandler(clients.Note, log))
	registerOrderRoutes(v1, handler.NewOrderHandler(clients.Order, log))
}
