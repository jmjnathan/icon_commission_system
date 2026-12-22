package withdrawal

type WithdrawalRequest struct {
	Date        string   `json:"date" binding:"required"`
	Period      string   `json:"period" binding:"required"`
	Amount      float64  `json:"amount" binding:"required,gt=0"`
	FromBank    string   `json:"from_bank" binding:"required,max=60"`
	FromNumber  string   `json:"from_number" binding:"max=40"`
	FromHolder  string   `json:"from_holder" binding:"max=100"`
	ToBank      string   `json:"to_bank" binding:"required,max=60"`
	ToNumber    string   `json:"to_number" binding:"required,max=40"`
	ToHolder    string   `json:"to_holder" binding:"required,max=100"`
	ReferenceNo string   `json:"reference_no" binding:"max=100"`
	ProofURLs   []string `json:"proof_urls" binding:"max=5,dive,required,max=500"`
	Notes       string   `json:"notes" binding:"max=1000"`
}

// Summary adalah posisi laba satu bulan dan saldo kas keseluruhan.
type Summary struct {
	Period    string  `json:"period"`
	Income    float64 `json:"income"`
	Expense   float64 `json:"expense"`
	Profit    float64 `json:"profit"`
	Withdrawn float64 `json:"withdrawn"`
	Available float64 `json:"available"`
	Balance   float64 `json:"balance"`
}
