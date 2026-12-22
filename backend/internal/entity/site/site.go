package site

import "time"

// SiteContent hanya satu baris (ID 1). Isinya JSON dto.Content yang sudah
// diperiksa; pengunjung hanya melihat Published.
type SiteContent struct {
	ID                uint   `gorm:"primaryKey"`
	Draft             string `gorm:"type:text;not null"`
	Published         string `gorm:"type:text;not null"`
	Version           int    `gorm:"not null;default:1"`
	DraftUsername     string
	DraftUpdatedAt    time.Time
	PublishedUsername string
	PublishedAt       time.Time
}

// SiteRevision menyimpan setiap versi yang pernah diterbitkan.
type SiteRevision struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Content         string    `gorm:"type:text;not null" json:"-"`
	CreatedUsername string    `json:"created_username"`
	CreatedAt       time.Time `json:"created_at"`
}

type SiteMedia struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	URL             string    `gorm:"uniqueIndex;not null" json:"url"`
	Name            string    `json:"name"`
	CreatedUsername string    `json:"created_username"`
	CreatedAt       time.Time `json:"created_at"`
}
