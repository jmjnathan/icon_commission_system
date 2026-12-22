package commission

type CommissionProgressRequest struct {
	ItemID  *uint  `json:"item_id"`
	Stage   string `json:"stage" binding:"required"`
	FileURL string `json:"file_url" binding:"required,http_url"`
	Note    string `json:"note" binding:"max=500"`
}
