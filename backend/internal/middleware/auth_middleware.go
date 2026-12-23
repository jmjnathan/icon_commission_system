package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/admin"
	"github.com/nathanchristiawan02/icon-commission-system-backend/pkg"
	"gorm.io/gorm"
)

func JWTAuthMiddleware(users repository.AdminRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token not found"})
			return
		}

		// Format header: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token format is incorrect"})
			return
		}

		claims, err := pkg.ParseToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid Token or expired"})
			return
		}

		// Dibaca dari database supaya akun yang dihapus atau diganti perannya
		// langsung kehilangan akses, tidak menunggu token kedaluwarsa.
		user, err := users.FindByID(claims.AdminID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Gagal memeriksa akun"})
			return
		}
		if err != nil || user.TokenVersion != claims.TokenVersion {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Sesi sudah berakhir, silakan login lagi"})
			return
		}

		c.Set("admin_id", user.ID)
		c.Set("username", user.Username)
		c.Set("name", user.Name)
		c.Set("role", user.Role)

		c.Next()
	}
}

// RequireAdmin menolak semua akun selain admin.
func RequireAdmin() gin.HandlerFunc {
	return requireRole(entity.RoleAdmin, "Hanya admin yang boleh membuka bagian ini")
}

// RequirePainter menolak semua akun selain pelukis.
func RequirePainter() gin.HandlerFunc {
	return requireRole(entity.RolePainter, "Hanya pelukis yang boleh mengubah bagian ini")
}

func requireRole(role, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": message})
			return
		}
		c.Next()
	}
}
