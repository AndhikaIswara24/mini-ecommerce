package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AndhikaIswara24/mini-ecommerce/internal/repository"
	"github.com/AndhikaIswara24/mini-ecommerce/internal/service"
	"github.com/gin-gonic/gin"
)

// TestProductHandlerUpdateAcceptsZeroStock memverifikasi binding 
// JSON mempertahankan stok nol yang dikirim.
func TestProductHandlerUpdateAcceptsZeroStock(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	productHandler := NewProductHandler(service.NewProductService(repository.NewMemoryRepo()))
	productHandler.Register(router.Group("/api/v1"))

	createResponse := performRequest(router, http.MethodPost, "/api/v1/products", `{
		"name":"Headphone Pro", "price":599000, "stock":12,
		"sku":"A1B2C3D4", "category":"electronics"
	}`)
	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want %d; body = %s", createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}

	updateResponse := performRequest(router, http.MethodPut, "/api/v1/products/1", `{"stock":0}`)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want %d; body = %s", updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}

	getResponse := performRequest(router, http.MethodGet, "/api/v1/products/1", "")
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d; body = %s", getResponse.Code, http.StatusOK, getResponse.Body.String())
	}
	if !bytes.Contains(getResponse.Body.Bytes(), []byte(`"stock":0`)) {
		t.Fatalf("GET body = %s, want stock 0", getResponse.Body.String())
	}
}

// performRequest mengirim request JSON 
// ke router Gin dan mengembalikan recorder-nya.
func performRequest(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}
