package purchase_order

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	poDto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/purchasing/purchase-order"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler"
	poUsecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/purchasing/purchase-order"
)

type PurchaseRequestHandler struct {
	usecase poUsecase.PurchaseRequestUsecase
}

func NewPurchaseRequestHandler(usecase poUsecase.PurchaseRequestUsecase) *PurchaseRequestHandler {
	return &PurchaseRequestHandler{usecase: usecase}
}

func requestID(c *gin.Context) uint {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	return uint(id)
}

func respondList(c *gin.Context, data []poDto.PurchaseRequestResponse, err error) {
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func respondDone(c *gin.Context, status int, err error) {
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(status, gin.H{"message": "Berhasil disimpan"})
}

func (h *PurchaseRequestHandler) GetAll(c *gin.Context) {
	data, err := h.usecase.GetAll()
	respondList(c, data, err)
}

func (h *PurchaseRequestHandler) GetForPainter(c *gin.Context) {
	data, err := h.usecase.GetForPainter()
	respondList(c, data, err)
}

func (h *PurchaseRequestHandler) Create(c *gin.Context) {
	var req poDto.CreatePurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, err)
		return
	}
	respondDone(c, http.StatusCreated, h.usecase.Create(req, c.GetString("username")))
}

func (h *PurchaseRequestHandler) DeleteOwn(c *gin.Context) {
	respondDone(c, http.StatusOK, h.usecase.DeleteOwn(requestID(c), c.GetString("username")))
}

func (h *PurchaseRequestHandler) Link(c *gin.Context) {
	var req poDto.LinkPurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, err)
		return
	}
	respondDone(c, http.StatusOK, h.usecase.Link(requestID(c), req.ProductID))
}

func (h *PurchaseRequestHandler) Reject(c *gin.Context) {
	var req poDto.RejectPurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, err)
		return
	}
	respondDone(c, http.StatusOK, h.usecase.Reject(requestID(c), req.Reason))
}
