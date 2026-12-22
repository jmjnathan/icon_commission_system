package inventory

type StockResponse struct {
	ProductID int     `json:"product_id"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	StockRole string  `json:"stock_role"`
	MinStock  float64 `json:"min_stock"`
	Stock     float64 `json:"stock"`

	// Satuan saat dibeli dan isinya; berbeda dari Unit untuk gold leaf.
	PurchaseUnit string  `json:"purchase_unit"`
	PackSize     float64 `json:"pack_size"`
	IsActive     bool    `json:"is_active"`
}

type ConsumptionRequest struct {
	ProductID int     `json:"product_id" binding:"required,gt=0"`
	Quantity  float64 `json:"quantity" binding:"required,gt=0"`
	Note      string  `json:"note" binding:"max=200"`
}

type AdjustmentRequest struct {
	ProductID      int      `json:"product_id" binding:"required,gt=0"`
	ActualQuantity *float64 `json:"actual_quantity" binding:"required,gte=0"`
	Note           string   `json:"note" binding:"required"`
}
