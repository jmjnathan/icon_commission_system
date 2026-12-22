package upload

import (
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	maxFileSize = 10 << 20 // 10 MB
	// Ruang untuk header multipart di luar isi file.
	maxBodySize = maxFileSize + 1<<20
)

var errTooLarge = errors.New("Ukuran file maksimal 10 MB")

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
	fileName, _, ok := SaveImage(c)
	if !ok {
		return
	}
	fileURL := fmt.Sprintf("%s/uploads/%s", baseURL(c), fileName)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"file_url": fileURL}})
}

// SaveImage menyimpan gambar dari field "file" ke folder uploads. Kalau gagal,
// jawaban errornya sudah dikirim dan ok bernilai false.
func SaveImage(c *gin.Context) (fileName, originalName string, ok bool) {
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

	newFileName, err := StoreImage(c, file)
	if errors.Is(err, errTooLarge) {
		respondTooLarge(c)
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	return newFileName, file.Filename, true
}

// LimitBody membatasi isi permintaan untuk sejumlah gambar sekaligus.
func LimitBody(c *gin.Context, files int64) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, files*maxFileSize+1<<20)
}

// StoreImage memeriksa isi gambar lalu menyimpannya ke folder uploads.
func StoreImage(c *gin.Context, file *multipart.FileHeader) (string, error) {
	if file.Size > maxFileSize {
		return "", errTooLarge
	}

	source, err := file.Open()
	if err != nil {
		return "", errors.New("File tidak bisa dibaca")
	}
	defer source.Close()

	header := make([]byte, 512)
	n, err := io.ReadFull(source, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", errors.New("File kosong atau tidak bisa dibaca")
	}

	ext, allowed := allowedTypes[http.DetectContentType(header[:n])]
	if !allowed {
		return "", errors.New("File harus berupa gambar JPG, PNG, WebP, atau GIF")
	}

	fileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	if err := c.SaveUploadedFile(file, filepath.Join("uploads", fileName)); err != nil {
		return "", errors.New("Gagal menyimpan file")
	}
	return fileName, nil
}

// Remove menghapus gambar yang batal dipakai.
func Remove(paths []string) {
	for _, path := range paths {
		if err := os.Remove(filepath.Join("uploads", filepath.Base(path))); err != nil {
			log.Println("Gagal menghapus file: ", err)
		}
	}
}

func respondTooLarge(c *gin.Context) {
	c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Ukuran file maksimal 10 MB"})
}
