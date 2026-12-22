package commission

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
)

const maxRevisionBody = 16 << 10

func paramID(c *gin.Context, name string) uint {
	id, _ := strconv.ParseUint(c.Param(name), 10, 32)
	return uint(id)
}

func respondDone(c *gin.Context, err error) {
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil disimpan"})
}

func (h *CommissionHandler) MoveStep(c *gin.Context) {
	var req dto.MoveStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}
	respondDone(c, h.usecase.MoveStep(
		paramID(c, "itemId"), c.Param("step"), req.Status, c.GetString("username"),
	))
}

func (h *CommissionHandler) AddGoldLeaf(c *gin.Context) {
	var req dto.GoldLeafRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}
	respondDone(c, h.usecase.AddGoldLeaf(paramID(c, "itemId"), req, c.GetString("username")))
}

func (h *CommissionHandler) DeleteGoldLeaf(c *gin.Context) {
	respondDone(c, h.usecase.DeleteGoldLeaf(
		paramID(c, "itemId"), paramID(c, "usageId"),
		c.GetString("username"),
	))
}

// RequestRevision tidak memakai login; token di link adalah kuncinya.
func (h *CommissionHandler) RequestRevision(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRevisionBody)

	var req dto.RevisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}
	respondDone(c, h.usecase.RequestRevision(c.Param("token"), req))
}

// ApproveItem juga tanpa login, sama seperti RequestRevision.
func (h *CommissionHandler) ApproveItem(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRevisionBody)

	var req dto.ApproveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}
	respondDone(c, h.usecase.ApproveItem(c.Param("token"), req.ItemID))
}

func (h *CommissionHandler) AssignPainter(c *gin.Context) {
	var req dto.AssignPainterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}
	respondDone(c, h.usecase.AssignPainter(paramID(c, "itemId"), req.Painter))
}

func (h *CommissionHandler) StartOrder(c *gin.Context) {
	respondDone(c, h.usecase.StartOrder(paramID(c, "id"), c.GetString("username")))
}

func (h *CommissionHandler) CancelStart(c *gin.Context) {
	respondDone(c, h.usecase.CancelStart(paramID(c, "id"), c.GetString("username")))
}

func (h *CommissionHandler) CompleteRevision(c *gin.Context) {
	respondDone(c, h.usecase.CompleteRevision(
		paramID(c, "id"), paramID(c, "revisionId"), c.GetString("username"),
	))
}

func (h *CommissionHandler) SetRevisionFee(c *gin.Context) {
	var req dto.RevisionFeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}

	result, err := h.usecase.SetRevisionFee(
		paramID(c, "id"), paramID(c, "revisionId"), *req.Fee, c.GetString("username"),
	)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *CommissionHandler) DeleteRevision(c *gin.Context) {
	result, err := h.usecase.DeleteRevision(
		paramID(c, "id"), paramID(c, "revisionId"), c.GetString("username"),
	)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}
