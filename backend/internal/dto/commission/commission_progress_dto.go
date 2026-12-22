package commission

type CommissionProgressRequest struct {
	Stage   string `json:"stage" binding:"required,oneof=sketsa warna_dasar pewarnaan gold_leaf finishing selesai"`
	FileURL string `json:"file_url" binding:"required,http_url"`
	Note    string `json:"note" binding:"max=500"`
}
