package site

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/site"
)

const (
	maxSections = 40
	maxItems    = 200
	maxPhotos   = 200
	maxLinks    = 20
	maxShort    = 300
	maxLong     = 5000
)

var (
	idPattern    = regexp.MustCompile(`^[a-z0-9-]{1,60}$`)
	imagePattern = regexp.MustCompile(`^/(uploads|landing)/[A-Za-z0-9._-]+$`)
	sectionTypes = map[string]bool{
		"hero": true, "collections": true, "quote": true, "testimonials": true,
		"commission": true, "story": true, "gallery": true, "text": true, "faq": true,
	}
)

// normalize memeriksa isi halaman dan memastikan semua daftar terkirim sebagai
// array, bukan null.
func normalize(content *dto.Content) error {
	s := &content.Settings
	if strings.TrimSpace(s.Brand) == "" {
		return errors.New("nama usaha wajib diisi")
	}
	if err := checkText(maxShort, s.Brand, s.Tagline, s.SEOTitle, s.WhatsApp, s.OrderLabel); err != nil {
		return err
	}
	if err := checkText(maxLong, s.SEODescription, s.WhatsAppMessage, s.FooterText); err != nil {
		return err
	}
	if err := checkImage(s.Logo); err != nil {
		return err
	}
	for _, links := range []*[]dto.Link{&s.Menu, &s.Socials} {
		if *links == nil {
			*links = []dto.Link{}
		}
		if len(*links) > maxLinks {
			return fmt.Errorf("maksimal %d link per daftar", maxLinks)
		}
		for _, link := range *links {
			if strings.TrimSpace(link.Label) == "" {
				return errors.New("nama link wajib diisi")
			}
			if err := checkText(maxShort, link.Label); err != nil {
				return err
			}
			if !validLink(link.URL) {
				return fmt.Errorf("alamat link \"%s\" tidak valid", link.Label)
			}
		}
	}

	if content.Sections == nil {
		content.Sections = []dto.Section{}
	}
	if len(content.Sections) > maxSections {
		return fmt.Errorf("maksimal %d bagian dalam satu halaman", maxSections)
	}
	ids := map[string]bool{}
	for i := range content.Sections {
		section := &content.Sections[i]
		if !sectionTypes[section.Type] {
			return fmt.Errorf("jenis bagian \"%s\" tidak dikenal", section.Type)
		}
		if err := checkID(ids, section.ID); err != nil {
			return err
		}
		if err := checkText(maxShort, section.Eyebrow, section.Title, section.Accent, section.Subtitle, section.ButtonLabel); err != nil {
			return err
		}
		if err := checkText(maxLong, section.Text); err != nil {
			return err
		}
		if err := checkImage(section.Image); err != nil {
			return err
		}
		if err := checkPhotos(&section.Photos); err != nil {
			return err
		}
		if section.Items == nil {
			section.Items = []dto.Item{}
		}
		if len(section.Items) > maxItems {
			return fmt.Errorf("maksimal %d isi dalam satu bagian", maxItems)
		}
		for j := range section.Items {
			item := &section.Items[j]
			// Dipakai sebagai alamat halaman koleksi, jadi unik di satu halaman.
			if err := checkID(ids, item.ID); err != nil {
				return err
			}
			if err := checkText(maxShort, item.Title, item.Subtitle); err != nil {
				return err
			}
			if err := checkText(maxLong, item.Text); err != nil {
				return err
			}
			if err := checkImage(item.Image); err != nil {
				return err
			}
			if item.Rating < 0 || item.Rating > 5 {
				return errors.New("bintang testimoni harus 0 sampai 5")
			}
			if err := checkPhotos(&item.Photos); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkID(seen map[string]bool, id string) error {
	if !idPattern.MatchString(id) || seen[id] {
		return errors.New("susunan halaman tidak valid, muat ulang editornya")
	}
	seen[id] = true
	return nil
}

func checkText(limit int, values ...string) error {
	for _, value := range values {
		if utf8.RuneCountInString(value) > limit {
			return fmt.Errorf("ada teks yang lebih dari %d karakter", limit)
		}
	}
	return nil
}

func checkImage(path string) error {
	if path != "" && !imagePattern.MatchString(path) {
		return errors.New("gambar harus dipilih dari Media")
	}
	return nil
}

func checkPhotos(photos *[]dto.Photo) error {
	if *photos == nil {
		*photos = []dto.Photo{}
	}
	if len(*photos) > maxPhotos {
		return fmt.Errorf("maksimal %d foto per daftar", maxPhotos)
	}
	for _, photo := range *photos {
		if photo.URL == "" {
			return errors.New("ada foto yang belum dipilih")
		}
		if err := checkImage(photo.URL); err != nil {
			return err
		}
		if err := checkText(maxShort, photo.Caption); err != nil {
			return err
		}
	}
	return nil
}

// validLink menolak skema seperti javascript: karena link tampil ke pengunjung.
func validLink(link string) bool {
	if link == "" || len(link) > 500 || strings.ContainsAny(link, " \t\r\n\\") {
		return false
	}
	if strings.HasPrefix(link, "#") {
		return idPattern.MatchString(link[1:])
	}
	if strings.HasPrefix(link, "/") {
		return !strings.HasPrefix(link, "//")
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return false
	}
	switch parsed.Scheme {
	case "http", "https":
		return parsed.Host != ""
	case "mailto", "tel":
		return parsed.Opaque != ""
	}
	return false
}
