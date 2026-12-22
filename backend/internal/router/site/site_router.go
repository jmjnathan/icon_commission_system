package site

import (
	"github.com/gin-gonic/gin"
	handler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/site"
)

// RegisterPublicRoutes dibuka pengunjung tanpa login.
func RegisterPublicRoutes(r *gin.Engine, h *handler.SiteHandler) {
	r.GET("/public/site", h.Published)
}

func RegisterSiteRoutes(rg *gin.RouterGroup, h *handler.SiteHandler) {
	rg.GET("/site", h.Editor)
	rg.PUT("/site/draft", h.SaveDraft)
	rg.POST("/site/publish", h.Publish)
	rg.POST("/site/discard", h.DiscardDraft)
	rg.GET("/site/revisions", h.Revisions)
	rg.POST("/site/revisions/:id/restore", h.RestoreRevision)
	rg.GET("/site/media", h.Media)
	rg.POST("/site/media", h.UploadMedia)
	rg.DELETE("/site/media/:id", h.DeleteMedia)
}
