package service

import (
	"time"

	"github.com/AndhikaIswara24/mini-ecommerce/internal/model"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/model/dto"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/repository"
)

// ProductService berisi operasi bisnis produk yang digunakan oleh HTTP handler.
type ProductService interface {
	Create(req dto.CreateProductRequest) (*model.Product, error)
	List() []model.Product
	Get(id uint) (*model.Product, error)
	Update(id uint, req dto.UpdateProductRequest) (*model.Product, error)
	Delete(id uint) error
}

// productService adalah implementasi konkret dari service produk.
type productService struct {
	repo repository.ProductRepository
}

// NewProductService membuat service produk dengan repository yang diberikan.
func NewProductService(r repository.ProductRepository) ProductService {
	return &productService{repo: r}
}

// Create mengubah request yang tervalidasi menjadi 
// produk dan mencatat waktu pembuatannya.
func (s *productService) Create(req dto.CreateProductRequest) (*model.Product, error) {
	now := time.Now().UTC()
	p := model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		SKU:         req.SKU,
		Category:    req.Category,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// List mengembalikan seluruh produk yang saat ini tersedia dalam katalog.
func (s *productService) List() []model.Product {
	return s.repo.FindAll()
}

// Get mengembalikan satu produk berdasarkan id.
func (s *productService) Get(id uint) (*model.Product, error) {
	return s.repo.FindByID(id)
}

// Update menerapkan hanya field yang dikirim klien dan mencatat waktu pembaruan.
func (s *productService) Update(id uint, req dto.UpdateProductRequest) (*model.Product, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.Stock != nil {
		p.Stock = *req.Stock
	}
	if req.SKU != nil {
		p.SKU = *req.SKU
	}
	if req.Category != nil {
		p.Category = *req.Category
	}
	p.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

// Delete menghapus produk berdasarkan id.
func (s *productService) Delete(id uint) error {
	return s.repo.Delete(id)
}
