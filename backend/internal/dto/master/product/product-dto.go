package product

type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required"`
	Unit        string  `json:"unit" validate:"required"`
	Description *string `json:"description"`
	IsStocked   *bool   `json:"is_stocked"`
	MinStock    float64 `json:"min_stock" binding:"gte=0"`
	StockRole   string  `json:"stock_role" binding:"omitempty,oneof=linen flannel hook gold_leaf wood consumable"`
	FabricWidth float64 `json:"fabric_width" binding:"gte=0,lte=1000"`
	PackSize    float64 `json:"pack_size" binding:"gte=0"`
	MaterialID  *uint   `json:"material_id"`
	BoardLength float64 `json:"board_length" binding:"gte=0,lte=300"`
	BoardWidth  float64 `json:"board_width" binding:"gte=0,lte=300"`
}

type UpdateProductRequest struct {
	Name        string  `json:"name" validate:"required"`
	Unit        string  `json:"unit" validate:"required"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
	IsStocked   *bool   `json:"is_stocked"`
	MinStock    float64 `json:"min_stock" binding:"gte=0"`
	StockRole   string  `json:"stock_role" binding:"omitempty,oneof=linen flannel hook gold_leaf wood consumable"`
	FabricWidth float64 `json:"fabric_width" binding:"gte=0,lte=1000"`
	PackSize    float64 `json:"pack_size" binding:"gte=0"`
	MaterialID  *uint   `json:"material_id"`
	BoardLength float64 `json:"board_length" binding:"gte=0,lte=300"`
	BoardWidth  float64 `json:"board_width" binding:"gte=0,lte=300"`
}

type ProductResponse struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Unit        string  `json:"unit"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
	IsStocked   bool    `json:"is_stocked"`
	MinStock    float64 `json:"min_stock"`
	StockRole   string  `json:"stock_role"`
	FabricWidth float64 `json:"fabric_width"`
	PackSize    float64 `json:"pack_size"`
	MaterialID  *uint   `json:"material_id"`
	BoardLength float64 `json:"board_length"`
	BoardWidth  float64 `json:"board_width"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}
