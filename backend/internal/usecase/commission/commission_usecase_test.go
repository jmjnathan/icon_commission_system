package commission

import (
	"testing"
	"time"
)

func TestCalculateTotalPrice(t *testing.T) {
	tests := []struct {
		name         string
		discountType string
		value        float64
		want         float64
		wantErr      bool
	}{
		{"tanpa diskon", "", 0, 300000, false},
		{"persen", "percent", 20, 240000, false},
		{"nominal", "fixed", 10000, 290000, false},
		{"nominal melebihi subtotal", "fixed", 500000, 0, false},
		{"persen lebih dari 100", "percent", 101, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculateTotalPrice(300000, tt.discountType, tt.value)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("got %v, %v; want %v, error %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestPaymentStatus(t *testing.T) {
	tests := []struct {
		total, paid float64
		want        string
	}{
		{100, 0, "unpaid"},
		{100, 40, "partial"},
		{100, 100, "paid"},
		{0, 0, "paid"},
	}

	for _, tt := range tests {
		if got := paymentStatus(tt.total, tt.paid); got != tt.want {
			t.Errorf("paymentStatus(%v, %v) = %q, want %q", tt.total, tt.paid, got, tt.want)
		}
	}
}

func TestPaymentDate(t *testing.T) {
	now := time.Date(2026, 12, 22, 8, 30, 0, 0, time.FixedZone("WIB", 7*3600))

	for _, value := range []string{"", "2026-12-22"} {
		if got, err := paymentDate(value, now); err != nil || !got.Equal(now) {
			t.Fatalf("%q: got %v, %v", value, got, err)
		}
	}

	got, err := paymentDate("2026-12-01", now)
	if err != nil || got.UTC().Format(time.DateOnly) != "2026-12-01" {
		t.Fatalf("lampau: got %v, %v", got, err)
	}

	for _, value := range []string{"2026-12-23", "2026-13-01"} {
		if _, err := paymentDate(value, now); err == nil {
			t.Fatalf("%q seharusnya ditolak", value)
		}
	}
}
