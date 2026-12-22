package site

import (
	"encoding/json"
	"time"
)

type Content struct {
	Settings Settings  `json:"settings"`
	Sections []Section `json:"sections"`
}

type Settings struct {
	Brand           string `json:"brand"`
	Tagline         string `json:"tagline"`
	Logo            string `json:"logo"`
	SEOTitle        string `json:"seo_title"`
	SEODescription  string `json:"seo_description"`
	WhatsApp        string `json:"whatsapp"`
	WhatsAppMessage string `json:"whatsapp_message"`
	FooterText      string `json:"footer_text"`
	OrderLabel      string `json:"order_label"`  // tulisan tombol; kosong memakai bawaan
	OrderClosed     bool   `json:"order_closed"` // form pemesanan sedang ditutup
	Menu            []Link `json:"menu"`
	Socials         []Link `json:"socials"`
}

type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Section memakai bentuk yang sama untuk semua jenis; field yang tidak dipakai
// jenisnya dibiarkan kosong.
type Section struct {
	ID          string  `json:"id"`
	Type        string  `json:"type"`
	Hidden      bool    `json:"hidden"`
	Eyebrow     string  `json:"eyebrow"`
	Title       string  `json:"title"`
	Accent      string  `json:"accent"`
	Subtitle    string  `json:"subtitle"`
	Text        string  `json:"text"`
	Image       string  `json:"image"`
	ButtonLabel string  `json:"button_label"`
	Items       []Item  `json:"items"`
	Photos      []Photo `json:"photos"`
}

type Item struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Subtitle string  `json:"subtitle"`
	Text     string  `json:"text"`
	Image    string  `json:"image"`
	Rating   int     `json:"rating"`
	Photos   []Photo `json:"photos"`
}

type Photo struct {
	URL     string `json:"url"`
	Caption string `json:"caption"`
}

type SaveDraftRequest struct {
	Content Content `json:"content"`
	Version int     `json:"version" binding:"required"`
}

type VersionRequest struct {
	Version int `json:"version" binding:"required"`
}

type EditorState struct {
	Content           json.RawMessage `json:"content"`
	Version           int             `json:"version"`
	HasChanges        bool            `json:"has_changes"`
	DraftUsername     string          `json:"draft_username"`
	DraftUpdatedAt    time.Time       `json:"draft_updated_at"`
	PublishedUsername string          `json:"published_username"`
	PublishedAt       time.Time       `json:"published_at"`
}
