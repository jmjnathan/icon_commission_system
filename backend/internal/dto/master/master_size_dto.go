package dto

type MasterSizeRequest struct {
	Name   string `json:"name" binding:"required"`
	Size   string `json:"size" binding:"required"`
	Status string `json:"status"`

	BasePrice         float64  `json:"base_price" binding:"gte=0"`
	GoldLeafPrice     *float64 `json:"gold_leaf_price" binding:"omitempty,gte=0"`
	RaisedBorderPrice *float64 `json:"raised_border_price" binding:"omitempty,gte=0"`
	BackMotifPrice    *float64 `json:"back_motif_price" binding:"omitempty,gte=0"`
}
