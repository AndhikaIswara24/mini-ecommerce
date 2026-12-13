package dto

// CreateProductRequest adalah payload tervalidasi yang diperlukan untuk membuat produk.
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,min=3,max=100"`
	Description string  `json:"description" binding:"omitempty,max=500"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"gte=0"`
	SKU         string  `json:"sku" binding:"required,alphanum,len=8"`
	Category    string  `json:"category" binding:"required,oneof=electronics fashion food books"`
}

// UpdateProductRequest adalah payload pembaruan sebagian. Pointer membedakan
// field yang tidak dikirim dari nilai nol yang dikirim, misalnya stok bernilai nol.
type UpdateProductRequest struct {
	Name        *string  `json:"name" binding:"omitempty,min=3,max=100"`
	Description *string  `json:"description" binding:"omitempty,max=500"`
	Price       *float64 `json:"price" binding:"omitempty,gt=0"`
	Stock       *int     `json:"stock" binding:"omitempty,gte=0"`
	SKU         *string  `json:"sku" binding:"omitempty,alphanum,len=8"`
	Category    *string  `json:"category" binding:"omitempty,oneof=electronics fashion food books"`
}
