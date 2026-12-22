package orderrequest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	commissionDTO "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/orderrequest"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/upload"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/orderrequest"
	usecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/orderrequest"
)

const maxPhotos = 3

type OrderRequestHandler struct {
	usecase usecase.OrderRequestUsecase
}

func NewOrderRequestHandler(usecase usecase.OrderRequestUsecase) *OrderRequestHandler {
	return &OrderRequestHandler{usecase: usecase}
}

func respond(c *gin.Context, data any, err error) {
	if errors.Is(err, repository.ErrProcessed) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (h *OrderRequestHandler) Options(c *gin.Context) {
	options, err := h.usecase.Options()
	respond(c, options, err)
}

// Submit dipakai pengunjung tanpa login. Isian dan fotonya dikirim sekaligus,
// supaya tidak ada tempat unggah terbuka dan foto tanpa permintaan.
func (h *OrderRequestHandler) Submit(c *gin.Context) {
	upload.LimitBody(c, maxPhotos)
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The form could not be read. Photos may be too large (max 10 MB each)."})
		return
	}
	var req dto.SubmitRequest
	if len(form.Value["data"]) != 1 || json.Unmarshal([]byte(form.Value["data"][0]), &req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The form could not be read"})
		return
	}
	if req.Website != "" {
		c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": 0}})
		return
	}
	photos := form.File["photos"]
	if len(photos) > maxPhotos {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You can attach up to 3 photos"})
		return
	}

	request, err := h.usecase.Build(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for _, photo := range photos {
		fileName, err := upload.StoreImage(c, photo)
		if err != nil {
			upload.Remove(request.Photos)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Photos must be JPG, PNG, WebP or GIF, max 10 MB each"})
			return
		}
		request.Photos = append(request.Photos, "/uploads/"+fileName)
	}
	if err := h.usecase.Save(request); err != nil {
		upload.Remove(request.Photos)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Your request could not be saved, please try again"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": request.ID}})
}

func requestID(c *gin.Context) uint {
	id, _ := strconv.Atoi(c.Param("id"))
	return uint(max(id, 0))
}

func (h *OrderRequestHandler) GetAll(c *gin.Context) {
	requests, err := h.usecase.GetAll()
	respond(c, requests, err)
}

func (h *OrderRequestHandler) CountNew(c *gin.Context) {
	total, err := h.usecase.CountNew()
	respond(c, total, err)
}

func (h *OrderRequestHandler) GetByID(c *gin.Context) {
	request, err := h.usecase.GetByID(requestID(c))
	respond(c, request, err)
}

func (h *OrderRequestHandler) Accept(c *gin.Context) {
	// Tanpa ShouldBindJSON: client_id 0 berarti client baru, isinya diperiksa
	// usecase setelah clientnya dibuat.
	var req commissionDTO.CommissionRequest
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Isi pesanan tidak bisa dibaca"})
		return
	}
	request, err := h.usecase.Accept(requestID(c), req, c.GetString("username"))
	respond(c, request, err)
}

func (h *OrderRequestHandler) Reject(c *gin.Context) {
	var req dto.RejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Alasan maksimal 300 karakter"})
		return
	}
	respond(c, nil, h.usecase.Reject(requestID(c), req.Reason, c.GetString("username")))
}

func (h *OrderRequestHandler) MarkContacted(c *gin.Context) {
	respond(c, nil, h.usecase.MarkContacted(requestID(c)))
}

func (h *OrderRequestHandler) Delete(c *gin.Context) {
	request, err := h.usecase.Delete(requestID(c))
	if err == nil {
		upload.Remove(request.Photos)
	}
	respond(c, nil, err)
}
