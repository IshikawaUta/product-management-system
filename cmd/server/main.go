package main

import (
    "context"
    "log"
    "net/http"
    "time"
    "os"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/joho/godotenv"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"

    "product-management-system/internal/handlers"
    "product-management-system/internal/repository"
    "product-management-system/internal/utils" // Penting untuk inisialisasi JWT_SECRET
)

func main() {
    // 1. Muat Variabel Lingkungan
    if err := godotenv.Load(); err != nil {
        log.Println("Peringatan: Tidak dapat memuat file .env.")
    }

    // Panggil utils.GenerateJWT untuk memastikan jwtKey diinisialisasi
    // (Walaupun kita tidak menggunakan nilainya di sini)
    if _, err := utils.GenerateJWT("test"); err != nil && err.Error() == "JWT Secret Key tidak diset" {
        log.Fatal("FATAL: JWT_SECRET tidak ditemukan di environment variables.")
    }
    
    mongoURI := os.Getenv("MONGO_URI")
    if mongoURI == "" {
        log.Fatal("FATAL: MONGO_URI tidak ditemukan di environment variables.")
    }
    
    // 2. Koneksi MongoDB
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
    if err != nil {
        log.Fatalf("Gagal terhubung ke MongoDB: %v", err)
    }
    defer client.Disconnect(ctx)

    if err = client.Ping(ctx, nil); err != nil {
        log.Fatalf("Gagal melakukan ping ke MongoDB: %v", err)
    }
    log.Println("✅ Berhasil terhubung ke MongoDB!")
    
    db := client.Database("product_management_db")

    // 3. Initialisasi Handler & Repository
    productRepo := repository.NewProductRepository(db)
    productHandler := handlers.NewProductHandler(productRepo)
    adminHandler := handlers.NewAdminHandler(db)

    // 4. Router Go-chi
    r := chi.NewRouter()
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)

    // A. Rute Otentikasi
    r.Post("/api/admin/login", adminHandler.LoginAdmin)
    r.Post("/api/admin/register", adminHandler.RegisterAdmin) // Hapus rute ini setelah Admin pertama dibuat!

    // B. Rute Produk (API)
    r.Route("/api/products", func(r chi.Router) {
        // Terapkan middleware otentikasi
        r.Use(handlers.AdminAuthMiddleware) 

        r.Post("/", productHandler.CreateProduct)          
        r.Get("/", productHandler.ListProducts)           
        r.Get("/{id}", productHandler.GetProductByID)     
        r.Put("/{id}", productHandler.UpdateProduct)       
        r.Delete("/{id}", productHandler.DeleteProduct)    
    })
    
    // C. Serving Static Files (HTML/CSS/JS)
    fileServer := http.FileServer(http.Dir("./web/static"))
    r.Handle("/*", fileServer) 

    log.Println("🚀 Server PMS dimulai di http://localhost:7070")
    if err := http.ListenAndServe("0.0.0.0:7070", r); err != nil { 
        log.Fatal(err)
    }
}