package upload

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	maxFileSize = 10 << 20 // 10 MB
	// Ruang untuk header multipart di luar isi file.
	maxBodySize = maxFileSize + 1<<20
)

// Ekstensi ditentukan dari isi file, bukan dari nama kiriman pengguna. Folder
// uploads bisa dibuka siapa saja, jadi HTML atau SVG tidak boleh masuk.
var allowedTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

func baseURL(c *gin.Context) string {
	if url := os.Getenv("PUBLIC_URL"); url != "" {
		return strings.TrimRight(url, "/")
	}
	return "http://" + c.Request.Host
}

func UploadFile(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodySize)

	file, err := c.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			respondTooLarge(c)
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "File tidak ditemukan"})
		return
	}

	if file.Size > maxFileSize {
		respondTooLarge(c)
		return
	}

	source, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File tidak bisa dibaca"})
		return
	}
	defer source.Close()

	header := make([]byte, 512)
	n, err := io.ReadFull(source, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File kosong atau tidak bisa dibaca"})
		return
	}

	ext, ok := allowedTypes[http.DetectContentType(header[:n])]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File harus berupa gambar JPG, PNG, WebP, atau GIF"})
		return
	}

	newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	savePath := fmt.Sprintf("uploads/%s", newFileName)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file"})
		return
	}

	fileURL := fmt.Sprintf("%s/uploads/%s", baseURL(c), newFileName)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"file_url": fileURL}})
}

func respondTooLarge(c *gin.Context) {
	c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Ukuran file maksimal 10 MB"})
}
