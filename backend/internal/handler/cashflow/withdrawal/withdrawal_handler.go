package withdrawal

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/cashflow/withdrawal"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler"
	usecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/cashflow/withdrawal"
)

type WithdrawalHandler struct {
	usecase usecase.WithdrawalUsecase
}

func NewWithdrawalHandler(usecase usecase.WithdrawalUsecase) *WithdrawalHandler {
	return &WithdrawalHandler{usecase: usecase}
}

func (h *WithdrawalHandler) GetAll(c *gin.Context) {
	items, err := h.usecase.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *WithdrawalHandler) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	item, err := h.usecase.GetByID(uint(id))
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (h *WithdrawalHandler) Summary(c *gin.Context) {
	excludeID, _ := strconv.Atoi(c.Query("exclude_id"))
	summary, err := h.usecase.Summary(c.Query("period"), uint(excludeID))
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": summary})
}

func (h *WithdrawalHandler) Create(c *gin.Context) {
	var req dto.WithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data penarikan belum lengkap atau tidak valid"})
		return
	}
	item, err := h.usecase.Create(req, c.GetString("username"))
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

func (h *WithdrawalHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.WithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data penarikan belum lengkap atau tidak valid"})
		return
	}
	item, err := h.usecase.Update(uint(id), req, c.GetString("username"))
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

func (h *WithdrawalHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.usecase.Delete(uint(id)); err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil dihapus"})
}
