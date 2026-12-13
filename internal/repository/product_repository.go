package repository

import (
	"errors"
	"sort"
	"sync"

	"github.com/AndhikaIswara24/mini-ecommerce/internal/model"
)

var (
	// ErrNotFound menandakan produk tidak tersedia di repository.
	ErrNotFound = errors.New("product not found")
	// ErrDuplicateSKU menandakan SKU yang diminta sudah dipakai produk lain.
	ErrDuplicateSKU = errors.New("duplicate SKU")
)

// ProductRepository mendefinisikan operasi penyimpanan yang dibutuhkan service produk.
type ProductRepository interface {
	Create(p *model.Product) error
	FindAll() []model.Product
	FindByID(id uint) (*model.Product, error)
	Update(p *model.Product) error
	Delete(id uint) error
}

// memoryRepo adalah implementasi ProductRepository yang aman untuk akses bersamaan
// dan tidak menyimpan data secara permanen.
type memoryRepo struct {
	mu     sync.RWMutex
	data   map[uint]model.Product
	nextID uint
}

// NewMemoryRepo membuat repository kosong dengan ID yang dimulai dari satu.
func NewMemoryRepo() ProductRepository {
	return &memoryRepo{data: map[uint]model.Product{}, nextID: 1}
}

// Create menetapkan ID lalu menyimpan produk apabila SKU-nya unik.
func (r *memoryRepo) Create(p *model.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, product := range r.data {
		if product.SKU == p.SKU {
			return ErrDuplicateSKU
		}
	}

	p.ID = r.nextID
	r.nextID++
	r.data[p.ID] = *p
	return nil
}

// FindAll mengembalikan produk berdasarkan ID agar respons API selalu konsisten.
func (r *memoryRepo) FindAll() []model.Product {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]model.Product, 0, len(r.data))
	for _, product := range r.data {
		products = append(products, product)
	}
	sort.Slice(products, func(i, j int) bool {
		return products[i].ID < products[j].ID
	})
	return products
}

// FindByID mengembalikan salinan produk agar pemanggil tidak mengubah data tersimpan secara langsung.
func (r *memoryRepo) FindByID(id uint) (*model.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, exists := r.data[id]
	if !exists {
		return nil, ErrNotFound
	}
	productCopy := product
	return &productCopy, nil
}

// Update mengganti produk yang ada setelah memastikan SKU-nya tetap unik.
func (r *memoryRepo) Update(p *model.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.data[p.ID]; !exists {
		return ErrNotFound
	}
	for id, product := range r.data {
		if id != p.ID && product.SKU == p.SKU {
			return ErrDuplicateSKU
		}
	}

	r.data[p.ID] = *p
	return nil
}

// Delete menghapus produk apabila produk tersebut tersedia.
func (r *memoryRepo) Delete(id uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.data[id]; !exists {
		return ErrNotFound
	}
	delete(r.data, id)
	return nil
}
