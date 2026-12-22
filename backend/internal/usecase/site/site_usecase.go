package site

import (
	_ "embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/site"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/site"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/site"
)

//go:embed default_content.json
var defaultContent []byte

type SiteUsecase interface {
	Published() (json.RawMessage, error)
	Editor() (*dto.EditorState, error)
	SaveDraft(req dto.SaveDraftRequest, username string) (*dto.EditorState, error)
	Publish(version int, username string) (*dto.EditorState, error)
	DiscardDraft(version int, username string) (*dto.EditorState, error)
	Revisions() ([]entity.SiteRevision, error)
	RestoreRevision(id uint, version int, username string) (*dto.EditorState, error)
	Media() ([]entity.SiteMedia, error)
	AddMedia(fileName, originalName, username string) (*entity.SiteMedia, error)
	DeleteMedia(id uint) error
}

type siteUsecase struct {
	repo repository.SiteRepository
}

func NewSiteUsecase(repo repository.SiteRepository) SiteUsecase {
	return &siteUsecase{repo: repo}
}

func parseDefault() (*dto.Content, error) {
	var content dto.Content
	err := json.Unmarshal(defaultContent, &content)
	return &content, err
}

// DefaultContent adalah halaman awal sebelum ada yang diubah lewat editor.
func DefaultContent() (string, error) {
	content, err := parseDefault()
	if err != nil {
		return "", err
	}
	return encode(content)
}

func encode(content *dto.Content) (string, error) {
	if err := normalize(content); err != nil {
		return "", err
	}
	encoded, err := json.Marshal(content)
	return string(encoded), err
}

func (u *siteUsecase) Published() (json.RawMessage, error) {
	content, err := u.repo.Get()
	if err != nil {
		return nil, err
	}
	return json.RawMessage(content.Published), nil
}

func (u *siteUsecase) Editor() (*dto.EditorState, error) {
	content, err := u.repo.Get()
	if err != nil {
		return nil, err
	}
	return &dto.EditorState{
		Content:           json.RawMessage(content.Draft),
		Version:           content.Version,
		HasChanges:        content.Draft != content.Published,
		DraftUsername:     content.DraftUsername,
		DraftUpdatedAt:    content.DraftUpdatedAt,
		PublishedUsername: content.PublishedUsername,
		PublishedAt:       content.PublishedAt,
	}, nil
}

func (u *siteUsecase) SaveDraft(req dto.SaveDraftRequest, username string) (*dto.EditorState, error) {
	content, err := encode(&req.Content)
	if err != nil {
		return nil, err
	}
	return u.after(u.repo.SaveDraft(content, req.Version, username))
}

func (u *siteUsecase) Publish(version int, username string) (*dto.EditorState, error) {
	return u.after(u.repo.Publish(version, username))
}

func (u *siteUsecase) DiscardDraft(version int, username string) (*dto.EditorState, error) {
	return u.after(u.repo.DiscardDraft(version, username))
}

func (u *siteUsecase) Revisions() ([]entity.SiteRevision, error) {
	return u.repo.Revisions()
}

func (u *siteUsecase) RestoreRevision(id uint, version int, username string) (*dto.EditorState, error) {
	return u.after(u.repo.RestoreRevision(id, version, username))
}

func (u *siteUsecase) after(err error) (*dto.EditorState, error) {
	if err != nil {
		return nil, err
	}
	return u.Editor()
}

func (u *siteUsecase) Media() ([]entity.SiteMedia, error) {
	return u.repo.Media()
}

func (u *siteUsecase) AddMedia(fileName, originalName, username string) (*entity.SiteMedia, error) {
	media := &entity.SiteMedia{
		URL:             "/uploads/" + fileName,
		Name:            filepath.Base(originalName),
		CreatedUsername: username,
	}
	return media, u.repo.AddMedia(media)
}

func (u *siteUsecase) DeleteMedia(id uint) error {
	media, err := u.repo.DeleteMedia(id)
	if err != nil {
		return err
	}
	// Catatannya sudah terhapus; file yang tertinggal tidak mengganggu.
	if err := os.Remove(filepath.Join("uploads", filepath.Base(media.URL))); err != nil {
		log.Println("Gagal menghapus file media:", err)
	}
	return nil
}
