package site

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/site"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/upload"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/site"
	usecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/site"
)

const maxContentSize = 2 << 20 // 2 MB

type SiteHandler struct {
	usecase usecase.SiteUsecase
}

func NewSiteHandler(usecase usecase.SiteUsecase) *SiteHandler {
	return &SiteHandler{usecase: usecase}
}

func respond(c *gin.Context, data any, err error) {
	if errors.Is(err, repository.ErrConflict) || errors.Is(err, repository.ErrMediaUsed) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (h *SiteHandler) Published(c *gin.Context) {
	content, err := h.usecase.Published()
	respond(c, content, err)
}

func (h *SiteHandler) Editor(c *gin.Context) {
	state, err := h.usecase.Editor()
	respond(c, state, err)
}

func (h *SiteHandler) SaveDraft(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxContentSize)
	var req dto.SaveDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Isi halaman tidak bisa dibaca"})
		return
	}
	state, err := h.usecase.SaveDraft(req, c.GetString("username"))
	respond(c, state, err)
}

func bindVersion(c *gin.Context) (int, bool) {
	var req dto.VersionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Versi halaman wajib dikirim"})
		return 0, false
	}
	return req.Version, true
}

func (h *SiteHandler) Publish(c *gin.Context) {
	if version, ok := bindVersion(c); ok {
		state, err := h.usecase.Publish(version, c.GetString("username"))
		respond(c, state, err)
	}
}

func (h *SiteHandler) DiscardDraft(c *gin.Context) {
	if version, ok := bindVersion(c); ok {
		state, err := h.usecase.DiscardDraft(version, c.GetString("username"))
		respond(c, state, err)
	}
}

func (h *SiteHandler) Revisions(c *gin.Context) {
	items, err := h.usecase.Revisions()
	respond(c, items, err)
}

func (h *SiteHandler) RestoreRevision(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if version, ok := bindVersion(c); ok {
		state, err := h.usecase.RestoreRevision(uint(id), version, c.GetString("username"))
		respond(c, state, err)
	}
}

func (h *SiteHandler) Media(c *gin.Context) {
	items, err := h.usecase.Media()
	respond(c, items, err)
}

func (h *SiteHandler) UploadMedia(c *gin.Context) {
	fileName, originalName, ok := upload.SaveImage(c)
	if !ok {
		return
	}
	media, err := h.usecase.AddMedia(fileName, originalName, c.GetString("username"))
	respond(c, media, err)
}

func (h *SiteHandler) DeleteMedia(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	respond(c, nil, h.usecase.DeleteMedia(uint(id)))
}
