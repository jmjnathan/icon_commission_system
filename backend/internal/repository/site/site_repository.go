package site

import (
	"errors"
	"strings"
	"time"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/site"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	contentID     = 1
	keepRevisions = 30
)

var (
	ErrConflict  = errors.New("halaman ini sudah diubah dari tempat lain, muat ulang editornya")
	ErrMediaUsed = errors.New("gambar ini masih dipakai di halaman atau di riwayat versi")
)

type SiteRepository interface {
	Seed(content string) error
	Get() (*entity.SiteContent, error)
	SaveDraft(content string, version int, username string) error
	Publish(version int, username string) error
	DiscardDraft(version int, username string) error
	Revisions() ([]entity.SiteRevision, error)
	RestoreRevision(id uint, version int, username string) error
	Media() ([]entity.SiteMedia, error)
	AddMedia(media *entity.SiteMedia) error
	DeleteMedia(id uint) (*entity.SiteMedia, error)
}

type siteRepository struct {
	db *gorm.DB
}

func NewSiteRepository(db *gorm.DB) SiteRepository {
	return &siteRepository{db: db}
}

// Seed mengisi halaman awal sekali saja.
func (r *siteRepository) Seed(content string) error {
	now := time.Now()
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&entity.SiteContent{
			ID: contentID, Draft: content, Published: content, Version: 1,
			DraftUpdatedAt: now, PublishedAt: now,
		})
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		return tx.Create(&entity.SiteRevision{Content: content}).Error
	})
}

func (r *siteRepository) Get() (*entity.SiteContent, error) {
	var content entity.SiteContent
	if err := r.db.First(&content, contentID).Error; err != nil {
		return nil, err
	}
	return &content, nil
}

func (r *siteRepository) SaveDraft(content string, version int, username string) error {
	return updateDraft(r.db, content, version, username)
}

// Versi ikut dicek supaya dua editor yang terbuka tidak saling menimpa.
func updateDraft(db *gorm.DB, content any, version int, username string) error {
	return update(db, version, map[string]any{
		"draft":            content,
		"draft_username":   username,
		"draft_updated_at": time.Now(),
	})
}

func update(db *gorm.DB, version int, values map[string]any) error {
	values["version"] = version + 1
	result := db.Model(&entity.SiteContent{}).
		Where("id = ? AND version = ?", contentID, version).
		Updates(values)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrConflict
	}
	return result.Error
}

func (r *siteRepository) Publish(version int, username string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := update(tx, version, map[string]any{
			"published":          gorm.Expr("draft"),
			"published_username": username,
			"published_at":       time.Now(),
		}); err != nil {
			return err
		}
		var content entity.SiteContent
		if err := tx.First(&content, contentID).Error; err != nil {
			return err
		}
		if err := tx.Create(&entity.SiteRevision{
			Content: content.Published, CreatedUsername: username,
		}).Error; err != nil {
			return err
		}
		return tx.Exec(
			"DELETE FROM site_revisions WHERE id NOT IN (SELECT id FROM site_revisions ORDER BY id DESC LIMIT ?)",
			keepRevisions,
		).Error
	})
}

func (r *siteRepository) DiscardDraft(version int, username string) error {
	return updateDraft(r.db, gorm.Expr("published"), version, username)
}

func (r *siteRepository) Revisions() ([]entity.SiteRevision, error) {
	var items []entity.SiteRevision
	err := r.db.Omit("content").Order("id desc").Find(&items).Error
	return items, err
}

func (r *siteRepository) RestoreRevision(id uint, version int, username string) error {
	var revision entity.SiteRevision
	if err := r.db.First(&revision, id).Error; err != nil {
		return err
	}
	return updateDraft(r.db, revision.Content, version, username)
}

func (r *siteRepository) Media() ([]entity.SiteMedia, error) {
	var items []entity.SiteMedia
	err := r.db.Order("id desc").Find(&items).Error
	return items, err
}

func (r *siteRepository) AddMedia(media *entity.SiteMedia) error {
	return r.db.Create(media).Error
}

func (r *siteRepository) DeleteMedia(id uint) (*entity.SiteMedia, error) {
	var media entity.SiteMedia
	if err := r.db.First(&media, id).Error; err != nil {
		return nil, err
	}
	content, err := r.Get()
	if err != nil {
		return nil, err
	}
	var inRevisions int64
	if err := r.db.Model(&entity.SiteRevision{}).
		Where("strpos(content, ?) > 0", media.URL).
		Count(&inRevisions).Error; err != nil {
		return nil, err
	}
	if inRevisions > 0 ||
		strings.Contains(content.Draft, media.URL) ||
		strings.Contains(content.Published, media.URL) {
		return nil, ErrMediaUsed
	}
	return &media, r.db.Delete(&media).Error
}
