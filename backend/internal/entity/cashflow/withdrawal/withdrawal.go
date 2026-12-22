package withdrawal

import (
	"time"

	shared "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
)

// OwnerWithdrawal adalah transfer laba dari kas usaha ke rekening owner.
// Ini bukan pengeluaran: saldo kas berkurang, tetapi laba bersih tidak.
type OwnerWithdrawal struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	DocumentNo string    `json:"document_no"`
	Date       time.Time `json:"date"`
	// Bulan laba yang diambil, YYYY-MM.
	Period string  `gorm:"index" json:"period"`
	Amount float64 `json:"amount"`

	FromBank   string `json:"from_bank"`
	FromNumber string `json:"from_number"`
	FromHolder string `json:"from_holder"`
	ToBank     string `json:"to_bank"`
	ToNumber   string `json:"to_number"`
	ToHolder   string `json:"to_holder"`

	ReferenceNo string   `json:"reference_no"`
	ProofURLs   []string `gorm:"serializer:json;type:text" json:"proof_urls"`
	Notes       string   `json:"notes"`

	// Perhitungan saat disimpan, supaya isi dokumennya tidak ikut berubah kalau
	// ada kas yang dicatat belakangan.
	PeriodIncome     float64 `json:"period_income"`
	PeriodExpense    float64 `json:"period_expense"`
	WithdrawnEarlier float64 `json:"withdrawn_earlier"`
	shared.BaseModel
}
