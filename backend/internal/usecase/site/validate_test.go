package site

import (
	"strings"
	"testing"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/site"
)

func TestDefaultContentIsValid(t *testing.T) {
	if _, err := DefaultContent(); err != nil {
		t.Fatal(err)
	}
}

func TestValidLink(t *testing.T) {
	for link, want := range map[string]bool{
		"#story": true, "/collections": true, "https://instagram.com/a": true,
		"mailto:a@b.c": true, "tel:+62812": true,
		"": false, "javascript:alert(1)": false, "JavaScript:alert(1)": false,
		"//evil.com": false, "/\\evil.com": false, "data:text/html,x": false,
		"https://": false, "#A b": false, "java\nscript:x": false,
	} {
		if got := validLink(link); got != want {
			t.Errorf("validLink(%q) = %v", link, got)
		}
	}
}

func TestNormalizeRejects(t *testing.T) {
	for name, change := range map[string]func(*dto.Content){
		"tanpa nama":      func(c *dto.Content) { c.Settings.Brand = " " },
		"jenis asing":     func(c *dto.Content) { c.Sections[0].Type = "html" },
		"id ganda":        func(c *dto.Content) { c.Sections[1].ID = c.Sections[0].ID },
		"gambar luar":     func(c *dto.Content) { c.Sections[0].Image = "https://x.y/a.png" },
		"gambar naik":     func(c *dto.Content) { c.Sections[0].Image = "/uploads/../.env" },
		"teks panjang":    func(c *dto.Content) { c.Sections[0].Text = strings.Repeat("a", maxLong+1) },
		"bintang 6":       func(c *dto.Content) { c.Sections[1].Items[0].Rating = 6 },
		"foto kosong":     func(c *dto.Content) { c.Sections[0].Photos = []dto.Photo{{}} },
		"link javascript": func(c *dto.Content) { c.Settings.Menu[0].URL = "javascript:x" },
	} {
		content, err := parseDefault()
		if err != nil {
			t.Fatal(err)
		}
		change(content)
		if normalize(content) == nil {
			t.Errorf("%s: seharusnya ditolak", name)
		}
	}
}
