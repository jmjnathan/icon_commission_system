package commission

import (
	"math"
	"testing"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	product "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
)

func sizedItem(size string) entity.CommissionItem {
	id := uint(1)
	item := entity.CommissionItem{SizeID: &id}
	item.Size.Size = size
	return item
}

func TestStockNeeded(t *testing.T) {
	custom := entity.CommissionItem{CustomLength: 25, CustomWidth: 30.5}
	tests := []struct {
		name  string
		item  entity.CommissionItem
		step  string
		width float64
		want  float64
	}{
		{"linen 10x12 = 14x16 cm", sizedItem("10x12"), stepLinen, 100, 0.0224},
		{"linen dengan spasi", sizedItem("40 x 60 cm"), stepLinen, 100, 0.2816},
		{"linen gulungan 150 cm", sizedItem("10x12"), stepLinen, 150, 224.0 / 15000},
		{"flanel seukuran media", sizedItem("10x12"), stepBackCover, 100, 0.012},
		{"flanel custom", custom, stepBackCover, 100, 0.07625},
		{"pengait", sizedItem("10x12"), stepHook, 0, 1},
	}
	for _, tt := range tests {
		got, err := stockNeeded(tt.item, tt.step, tt.width)
		if err != nil || math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("%s: %v, %v", tt.name, got, err)
		}
	}
	if _, err := stockNeeded(sizedItem("besar"), stepLinen, 100); err == nil {
		t.Error("ukuran yang tidak terbaca seharusnya ditolak")
	}
}

func TestStepsFollowOptions(t *testing.T) {
	if got := len(stepsOf(entity.CommissionItem{})); got != 13 {
		t.Errorf("tanpa pilihan: %d tahap", got)
	}
	full := entity.CommissionItem{GoldLeaf: true, RaisedBorder: true, Hook: true, BackCover: backCoverMotif}
	if got := len(stepsOf(full)); got != 17 {
		t.Errorf("semua pilihan: %d tahap", got)
	}
	if usesStock(full, stepBackCover) {
		t.Error("motif tidak memakai flanel")
	}
	for step := range stockRoles {
		if !isProgressStage(step) {
			t.Errorf("%s bukan tahap kerja", step)
		}
	}
}

func TestOrderStatus(t *testing.T) {
	finish := func(shipped bool) entity.CommissionItem {
		item := entity.CommissionItem{}
		for _, s := range stepsOf(item) {
			if s.Step != stepShipped || shipped {
				s.Status = stepDone
				item.Steps = append(item.Steps, s)
			}
		}
		return item
	}
	tests := []struct {
		items []entity.CommissionItem
		want  string
	}{
		{[]entity.CommissionItem{finish(false), {}}, statusInProgress},
		{[]entity.CommissionItem{finish(false), finish(true)}, statusCompleted},
		{[]entity.CommissionItem{finish(true), finish(true)}, statusDelivered},
	}
	for _, tt := range tests {
		if got := orderStatusOf(tt.items); got != tt.want {
			t.Errorf("%s, seharusnya %s", got, tt.want)
		}
	}
}

func TestFitsBoard(t *testing.T) {
	material, other := uint(1), uint(2)
	board := product.MasterProduct{MaterialID: &material, BoardLength: 13, BoardWidth: 16}
	with := func(item entity.CommissionItem, id uint) entity.CommissionItem {
		item.MaterialID = id
		return item
	}
	tests := []struct {
		name  string
		item  entity.CommissionItem
		board product.MasterProduct
		want  bool
	}{
		{"sama", with(sizedItem("13 x 16"), material), board, true},
		{"terputar", with(entity.CommissionItem{CustomLength: 16, CustomWidth: 13}, material), board, true},
		{"ukuran lain", with(sizedItem("15x20"), material), board, false},
		{"bahan lain", with(sizedItem("13x16"), other), board, false},
		{"ukuran tak terbaca", with(sizedItem("besar"), material), board, false},
		{"papan belum diatur", with(sizedItem("13x16"), material), product.MasterProduct{}, false},
	}
	for _, tt := range tests {
		if got := fitsBoard(tt.item, tt.board); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}
