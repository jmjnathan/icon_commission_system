package admin

import "time"

const (
	RoleAdmin   = "admin"
	RolePainter = "painter"
)

type Admin struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"unique;not null" json:"username"`
	// Nama yang ditampilkan; kosong berarti memakai username.
	Name     string `gorm:"not null;default:''" json:"name"`
	Password string `gorm:"not null" json:"-"`
	Role     string `gorm:"not null;default:admin" json:"role"`

	// Dinaikkan saat password atau peran berubah supaya login lama berakhir.
	TokenVersion int `gorm:"not null;default:0" json:"-"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
