package orderrequest

import (
	"testing"
	"time"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/orderrequest"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/orderrequest"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/orderrequest"
)

func TestNormalizePhone(t *testing.T) {
	for input, want := range map[string]string{
		"0812-3456-7890": "6281234567890", "+62 812 3456 7890": "6281234567890",
		"81234567890": "6281234567890", "+1 415 555 0100": "14155550100",
		"0812": "", "halo": "", "": "",
	} {
		if got := NormalizePhone(input); got != want {
			t.Errorf("%q: dapat %q, seharusnya %q", input, got, want)
		}
	}
}

func TestBuildRequest(t *testing.T) {
	price := 1.0
	size, unknown := uint(6), uint(99)
	masters := &repository.Masters{
		Saints: []master.MasterSaints{{ID: 4, Name: "Christ Pantocrator"}},
		Sizes:  []master.MasterSize{{ID: 6, Name: "Medium", Size: "15x20", GoldLeafPrice: &price}},
	}
	today := time.Date(2026, 12, 23, 1, 0, 0, 0, time.Local)
	valid := func() dto.SubmitRequest {
		return dto.SubmitRequest{
			Name: " Maria ", Phone: "081234567890", City: "Semarang", Country: "Indonesia", Deadline: "2026-12-23",
			Items: []entity.Item{{Subject: "christ pantocrator", SizeID: &size, SizeName: "palsu", GoldLeaf: true, RaisedBorder: true}},
		}
	}

	got, err := buildRequest(valid(), masters, today)
	if err != nil {
		t.Fatal(err)
	}
	item := got.Items[0]
	if got.Name != "Maria" || item.SaintID == nil || *item.SaintID != 4 || item.SizeName != "Medium (15x20)" ||
		!item.GoldLeaf || item.RaisedBorder {
		t.Fatalf("isi tidak sesuai: %+v", got)
	}

	for name, change := range map[string]func(*dto.SubmitRequest){
		"nama kosong":      func(r *dto.SubmitRequest) { r.Name = " " },
		"nomor salah":      func(r *dto.SubmitRequest) { r.Phone = "0812" },
		"email salah":      func(r *dto.SubmitRequest) { r.Email = "a@" },
		"tanggal lewat":    func(r *dto.SubmitRequest) { r.Deadline = "2026-12-22" },
		"tanpa ikon":       func(r *dto.SubmitRequest) { r.Items = nil },
		"terlalu banyak":   func(r *dto.SubmitRequest) { r.Items = make([]entity.Item, 6) },
		"ukuran asing":     func(r *dto.SubmitRequest) { r.Items[0].SizeID = &unknown },
		"bahan asing":      func(r *dto.SubmitRequest) { r.Items[0].MaterialID = &unknown },
		"custom kekecilan": func(r *dto.SubmitRequest) { r.Items[0].SizeID = nil; r.Items[0].CustomLength = 5 },
		"belakang asing":   func(r *dto.SubmitRequest) { r.Items[0].BackCover = "x" },
	} {
		req := valid()
		change(&req)
		if _, err := buildRequest(req, masters, today); err == nil {
			t.Errorf("%s seharusnya ditolak", name)
		}
	}
}
