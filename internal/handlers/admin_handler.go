package handlers

import (
    "encoding/json"
    "net/http"
    "product-management-system/internal/models"
    "product-management-system/internal/utils"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/mongo"
    "log"
)

type AdminHandler struct {
    AdminCollection *mongo.Collection
}

func NewAdminHandler(db *mongo.Database) *AdminHandler {
    return &AdminHandler{
        AdminCollection: db.Collection("admins"),
    }
}

// RegisterAdmin: Gunakan endpoint ini HANYA SEKALI untuk membuat admin pertama
func (h *AdminHandler) RegisterAdmin(w http.ResponseWriter, r *http.Request) {
    // Cek apakah sudah ada admin
    count, _ := h.AdminCollection.CountDocuments(r.Context(), bson.M{})
    if count > 0 {
        http.Error(w, "Admin sudah ada. Tidak bisa mendaftar ulang.", http.StatusForbidden)
        return
    }

    // Default Credentials
    username := "admin"
    password := "123456" 
    
    hashedPwd, err := utils.HashPassword(password)
    if err != nil {
        http.Error(w, "Gagal mengenkripsi password", http.StatusInternalServerError)
        return
    }
    
    admin := models.Admin{
        Username: username,
        Password: hashedPwd,
    }
    
    _, err = h.AdminCollection.InsertOne(r.Context(), admin)
    if err != nil {
        log.Println("DB Insert Error:", err)
        http.Error(w, "Gagal membuat admin", http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{"message": "Admin 'admin' berhasil dibuat (password: 123456). Hapus endpoint ini segera."})
}

// LoginAdmin menangani proses login admin
func (h *AdminHandler) LoginAdmin(w http.ResponseWriter, r *http.Request) {
    var input models.LoginInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
        return
    }

    var admin models.Admin
    err := h.AdminCollection.FindOne(r.Context(), bson.M{"username": input.Username}).Decode(&admin)
    if err != nil {
        if err == mongo.ErrNoDocuments {
            http.Error(w, "Username atau password salah", http.StatusUnauthorized)
            return
        }
        log.Println("DB Error:", err)
        http.Error(w, "Server error", http.StatusInternalServerError)
        return
    }

    if !utils.CheckPasswordHash(input.Password, admin.Password) {
        http.Error(w, "Username atau password salah", http.StatusUnauthorized)
        return
    }

    tokenString, err := utils.GenerateJWT(admin.Username)
    if err != nil {
        log.Println("JWT Error:", err)
        http.Error(w, "Gagal membuat token", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}