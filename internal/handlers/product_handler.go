package handlers

import (
    "encoding/json"
    "net/http"
    "product-management-system/internal/models"
    "product-management-system/internal/repository"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo"
    "github.com/go-chi/chi/v5"
    "log"
)

type ProductHandler struct {
    Repo *repository.ProductRepository
}

func NewProductHandler(repo *repository.ProductRepository) *ProductHandler {
    return &ProductHandler{Repo: repo}
}

// CreateProduct (POST /api/products)
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
    var input models.ProductInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Invalid request payload", http.StatusBadRequest)
        return
    }
    
    if input.Name == "" || input.Price <= 0 {
        http.Error(w, "Nama dan Harga diperlukan.", http.StatusBadRequest)
        return
    }

    product := &models.Product{
        Name:        input.Name,
        Description: input.Description,
        Price:       input.Price,
        Stock:       input.Stock,
    }

    _, err := h.Repo.Create(r.Context(), product)
    if err != nil {
        log.Println("Create Product Error:", err)
        http.Error(w, "Failed to create product", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusCreated)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(product)
}

// ListProducts (GET /api/products)
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
    products, err := h.Repo.GetAll(r.Context())
    if err != nil {
        log.Println("List Products Error:", err)
        http.Error(w, "Failed to retrieve products", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(products)
}

// GetProductByID (GET /api/products/{id})
func (h *ProductHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    objectID, err := primitive.ObjectIDFromHex(idStr)
    if err != nil {
        http.Error(w, "Invalid ID format", http.StatusBadRequest)
        return
    }

    product, err := h.Repo.GetByID(r.Context(), objectID)
    if err != nil {
        if err == mongo.ErrNoDocuments {
            http.Error(w, "Product not found", http.StatusNotFound)
            return
        }
        log.Println("Get Product Error:", err)
        http.Error(w, "Failed to retrieve product", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(product)
}

// UpdateProduct (PUT /api/products/{id})
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    objectID, err := primitive.ObjectIDFromHex(idStr)
    if err != nil {
        http.Error(w, "Invalid ID format", http.StatusBadRequest)
        return
    }

    var input models.ProductInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Invalid request payload", http.StatusBadRequest)
        return
    }

    result, err := h.Repo.Update(r.Context(), objectID, &input)
    if err != nil {
        log.Println("Update Product Error:", err)
        http.Error(w, "Failed to update product", http.StatusInternalServerError)
        return
    }
    
    if result.MatchedCount == 0 {
        http.Error(w, "Product not found", http.StatusNotFound)
        return
    }

    w.WriteHeader(http.StatusOK)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "Product updated successfully"})
}

// DeleteProduct (DELETE /api/products/{id})
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    objectID, err := primitive.ObjectIDFromHex(idStr)
    if err != nil {
        http.Error(w, "Invalid ID format", http.StatusBadRequest)
        return
    }

    result, err := h.Repo.Delete(r.Context(), objectID)
    if err != nil {
        log.Println("Delete Product Error:", err)
        http.Error(w, "Failed to delete product", http.StatusInternalServerError)
        return
    }

    if result.DeletedCount == 0 {
        http.Error(w, "Product not found", http.StatusNotFound)
        return
    }

    w.WriteHeader(http.StatusOK)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"message": "Product deleted successfully"})
}