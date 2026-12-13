package service

import (
	"errors"
	"testing"

	"github.com/AndhikaIswara24/mini-ecommerce/internal/model/dto"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/repository"
)

// TestProductServiceCreateAndUpdate memverifikasi penyimpanan produk, timestamp,
// pembaruan sebagian, dan keunikan SKU melalui lapisan bisnis.
func TestProductServiceCreateAndUpdate(t *testing.T) {
	productService := NewProductService(repository.NewMemoryRepo())
	firstProduct, err := productService.Create(createProductRequest("A1B2C3D4"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if firstProduct.ID != 1 {
		t.Fatalf("Create() ID = %d, want 1", firstProduct.ID)
	}
	if firstProduct.CreatedAt.IsZero() || firstProduct.UpdatedAt.IsZero() {
		t.Fatal("Create() must populate product timestamps")
	}

	stock := 0
	updatedProduct, err := productService.Update(firstProduct.ID, dto.UpdateProductRequest{Stock: &stock})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updatedProduct.Stock != 0 {
		t.Fatalf("Update() stock = %d, want 0", updatedProduct.Stock)
	}

	if _, err := productService.Create(createProductRequest("A1B2C3D4")); !errors.Is(err, repository.ErrDuplicateSKU) {
		t.Fatalf("Create() duplicate SKU error = %v, want ErrDuplicateSKU", err)
	}
}

// TestProductServiceListOrdersProductsByID memastikan klien menerima urutan katalog yang konsisten.
func TestProductServiceListOrdersProductsByID(t *testing.T) {
	productService := NewProductService(repository.NewMemoryRepo())
	if _, err := productService.Create(createProductRequest("A1B2C3D4")); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	if _, err := productService.Create(createProductRequest("E5F6G7H8")); err != nil {
		t.Fatalf("second Create() error = %v", err)
	}

	products := productService.List()
	if len(products) != 2 || products[0].ID != 1 || products[1].ID != 2 {
		t.Fatalf("List() = %#v, want products ordered by ID", products)
	}
}

// createProductRequest mengembalikan fixture request valid untuk test service produk.
func createProductRequest(sku string) dto.CreateProductRequest {
	return dto.CreateProductRequest{
		Name:     "Headphone Pro",
		Price:    599000,
		Stock:    12,
		SKU:      sku,
		Category: "electronics",
	}
}
