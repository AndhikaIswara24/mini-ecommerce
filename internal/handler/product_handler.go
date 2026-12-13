package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/AndhikaIswara24/mini-ecommerce/internal/apperror"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/model/dto"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/repository"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/service"
	"github.com/gin-gonic/gin"
)

// ProductHandler menerjemahkan request HTTP produk menjadi pemanggilan service.
type ProductHandler struct {
	svc service.ProductService
}


// NewProductHandler membuat HTTP handler yang menggunakan service bisnis produk.
func NewProductHandler(s service.ProductService) *ProductHandler {
	return &ProductHandler{svc: s}
}

// Register menambahkan seluruh endpoint produk ke grup route API yang diberikan.
func (h *ProductHandler) Register(rg *gin.RouterGroup) {
	products := rg.Group("/products")
	products.POST("", h.Create)
	products.GET("", h.List)
	products.GET("/:id", h.Get)
	products.PUT("/:id", h.Update)
	products.DELETE("/:id", h.Delete)
}

// Create memvalidasi request produk lalu menambahkannya ke katalog.
func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "validasi gagal",
			"error":   apperror.ParseValidation(err)})
		return
	}

	product, err := h.svc.Create(req)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateSKU) {
			c.JSON(http.StatusConflict, gin.H{"message": "SKU sudah digunakan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "terjadi kesalahan pada server"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": product})
}

// List mengembalikan seluruh katalog produk.
func (h *ProductHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"data": h.svc.List()})
}

// Get mengembalikan produk untuk id path yang valid.
func (h *ProductHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	product, err := h.svc.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "produk tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": product})
}

// Update memvalidasi lalu menerapkan field yang dikirim ke produk yang ada.
func (h *ProductHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "validasi gagal",
			"error":   apperror.ParseValidation(err)})
		return
	}
	product, err := h.svc.Update(id, req)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "produk tidak ditemukan"})
			return
		}
		if errors.Is(err, repository.ErrDuplicateSKU) {
			c.JSON(http.StatusConflict, gin.H{"message": "SKU sudah digunakan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "terjadi kesalahan pada server"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": product})
}

// Delete menghapus produk untuk id path yang valid.
func (h *ProductHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "produk tidak ditemukan"})
		return
	}
	c.Status(http.StatusNoContent)
}

// parseID membaca id produk positif tanpa tanda dari path request.
func parseID(c *gin.Context) (uint, bool) {
	n, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || n == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "id tidak valid"})
		return 0, false
	}
	return uint(n), true
}
