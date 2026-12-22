package purchase_order

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	poDto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/purchasing/purchase-order"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler"
	poUsecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/purchasing/purchase-order"
)

type PurchaseOrderHandler struct {
	usecase poUsecase.PurchaseOrderUsecase
}

func NewPurchaseOrderHandler(
	usecase poUsecase.PurchaseOrderUsecase,
) *PurchaseOrderHandler {
	return &PurchaseOrderHandler{
		usecase: usecase,
	}
}

func (h *PurchaseOrderHandler) GetAll(c *gin.Context) {

	data, err := h.usecase.GetAll(c.Request.Context())

	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}

func (h *PurchaseOrderHandler) GetByID(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid purchase order id",
		})
		return
	}

	data, err := h.usecase.GetByID(
		c.Request.Context(),
		id,
	)

	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}

func (h *PurchaseOrderHandler) GetItems(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid purchase order id",
		})
		return
	}

	data, err := h.usecase.GetItems(
		c.Request.Context(),
		id,
	)

	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}

func (h *PurchaseOrderHandler) Create(c *gin.Context) {

	var req poDto.CreatePurchaseOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	data, err := h.usecase.Create(
		c.Request.Context(),
		req,
	)

	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "purchase order created successfully",
		"data":    data,
	})
}

func (h *PurchaseOrderHandler) Update(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid purchase order id",
		})
		return
	}

	var req poDto.UpdatePurchaseOrderRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	data, err := h.usecase.Update(
		c.Request.Context(),
		id,
		req,
	)

	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "purchase order updated successfully",
		"data":    data,
	})
}

func (h *PurchaseOrderHandler) Submit(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid purchase order id",
		})
		return
	}

	// Body boleh kosong: submit tanpa mencatat pembayaran.
	var req poDto.SubmitPurchaseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		handler.RespondError(c, err)
		return
	}

	err = h.usecase.Submit(
		c.Request.Context(),
		id,
		req,
		c.GetString("username"),
	)

	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "purchase order submitted successfully",
	})
}

func (h *PurchaseOrderHandler) Delete(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid purchase order id",
		})
		return
	}

	err = h.usecase.Delete(
		c.Request.Context(),
		id,
	)

	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "purchase order deleted successfully",
	})
}

func (h *PurchaseOrderHandler) Pay(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req poDto.PurchaseOrderPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, err)
		return
	}

	if err := h.usecase.Pay(c.Request.Context(), id, req, c.GetString("username")); err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pembayaran berhasil dicatat"})
}

func (h *PurchaseOrderHandler) GetReceipts(c *gin.Context) {
	data, err := h.usecase.GetReceipts(c.Request.Context())
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (h *PurchaseOrderHandler) Receive(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req poDto.GoodsReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, err)
		return
	}

	data, err := h.usecase.Receive(c.Request.Context(), id, req, c.GetString("username"))
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": data})
}

func (h *PurchaseOrderHandler) Close(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.usecase.Close(c.Request.Context(), id); err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dokumen berhasil ditutup"})
}

func (h *PurchaseOrderHandler) Cancel(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.usecase.Cancel(c.Request.Context(), id); err != nil {
		handler.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Dokumen berhasil dibatalkan"})
}
