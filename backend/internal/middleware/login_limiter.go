package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	maxLoginAttempts = 5
	loginWindow      = 15 * time.Minute
	maxLoginBody     = 4 << 10

	maxSubmissions = 10
)

type loginAttempts struct {
	count int
	until time.Time
}

type loginLimiter struct {
	max      int
	mu       sync.Mutex
	attempts map[string]loginAttempts
}

// take mencatat satu percobaan dan mengembalikan false kalau jatahnya habis.
func (l *loginLimiter) take(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	for k, a := range l.attempts {
		if now.After(a.until) {
			delete(l.attempts, k)
		}
	}

	attempt, exists := l.attempts[key]
	if !exists {
		attempt.until = now.Add(loginWindow)
	}
	if attempt.count >= l.max {
		return false
	}

	attempt.count++
	l.attempts[key] = attempt
	return true
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

// LimitLogin membatasi tebakan password per username dari satu alamat.
func LimitLogin() gin.HandlerFunc {
	limiter := &loginLimiter{max: maxLoginAttempts, attempts: map[string]loginAttempts{}}

	return func(c *gin.Context) {
		body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxLoginBody))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Permintaan tidak valid"})
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))

		var req struct {
			Username string `json:"username"`
		}
		_ = json.Unmarshal(body, &req) // isi yang rusak ditolak oleh handler

		key := c.ClientIP() + "|" + strings.ToLower(req.Username)
		if !limiter.take(key, time.Now()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Terlalu banyak percobaan login. Coba lagi dalam 15 menit.",
			})
			return
		}

		c.Next()

		if c.Writer.Status() == http.StatusOK {
			limiter.reset(key)
		}
	}
}

// LimitSubmissions membatasi kiriman form pengunjung dari satu alamat.
func LimitSubmissions() gin.HandlerFunc {
	limiter := &loginLimiter{max: maxSubmissions, attempts: map[string]loginAttempts{}}

	return func(c *gin.Context) {
		if !limiter.take(c.ClientIP(), time.Now()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests. Please try again in 15 minutes.",
			})
			return
		}
		c.Next()
	}
}
