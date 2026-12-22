package product

type CreateProductRequest struct {
	Name        string  `json:"name" validate:"required"`
	Unit        string  `json:"unit" validate:"required"`
	Description *string `json:"description"`
	IsStocked   *bool   `json:"is_stocked"`
	MinStock    float64 `json:"min_stock" binding:"gte=0"`
}

type UpdateProductRequest struct {
	Name        string  `json:"name" validate:"required"`
	Unit        string  `json:"unit" validate:"required"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
	IsStocked   *bool   `json:"is_stocked"`
	MinStock    float64 `json:"min_stock" binding:"gte=0"`
}

type ProductResponse struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Unit        string  `json:"unit"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
	IsStocked   bool    `json:"is_stocked"`
	MinStock    float64 `json:"min_stock"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}
