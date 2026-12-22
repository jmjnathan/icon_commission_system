package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RespondError mengirim 404 untuk data yang tidak ada dan 400 untuk selebihnya.
// Pesannya dikirim di dua field karena halaman lama membaca field yang berbeda.
func RespondError(c *gin.Context, err error) {
	status := http.StatusBadRequest
	message := err.Error()

	if errors.Is(err, gorm.ErrRecordNotFound) {
		status = http.StatusNotFound
		message = "Data tidak ditemukan"
	}

	// 23503: masih direferensikan (atau mereferensikan) data lain.
	if strings.Contains(message, "SQLSTATE 23503") {
		message = "Data ini masih terhubung dengan data lain"
	}

	c.JSON(status, gin.H{"error": message, "message": message})
}
