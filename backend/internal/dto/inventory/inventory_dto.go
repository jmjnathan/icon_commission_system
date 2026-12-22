package inventory

type StockResponse struct {
	ProductID int     `json:"product_id"`
	Name      string  `json:"name"`
	Unit      string  `json:"unit"`
	MinStock  float64 `json:"min_stock"`
	Stock     float64 `json:"stock"`
}

type AdjustmentRequest struct {
	ProductID      int      `json:"product_id" binding:"required,gt=0"`
	ActualQuantity *float64 `json:"actual_quantity" binding:"required,gte=0"`
	Note           string   `json:"note" binding:"required"`
}
