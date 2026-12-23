package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	handler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/admin"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/middleware"
)

func RegisterAuthRoutes(router *gin.Engine, h *handler.AuthHandler) {
	router.POST("/login", middleware.LimitLogin(), h.Login)
}

func RegisterMeRoute(rg *gin.RouterGroup, h *handler.AuthHandler) {
	rg.PUT("/me/password", h.ChangePassword)
	rg.GET("/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"admin_id": c.MustGet("admin_id"),
			"name":     c.GetString("name"),
			"username": c.MustGet("username"),
			"role":     c.MustGet("role"),
		})
	})
}

func RegisterUserRoutes(rg *gin.RouterGroup, h *handler.UserHandler) {
	rg.GET("/users", h.GetAll)
	rg.POST("/users", h.Create)
	rg.PUT("/users/:id", h.Update)
	rg.DELETE("/users/:id", h.Delete)
}
