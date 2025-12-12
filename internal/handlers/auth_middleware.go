package handlers

import (
    "context"
    "net/http"
    "strings"
    "product-management-system/internal/utils" 
)

// AdminAuthMiddleware memverifikasi token JWT
func AdminAuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Unauthorized: Token diperlukan", http.StatusUnauthorized)
            return
        }

        tokenParts := strings.Split(authHeader, " ")
        if len(tokenParts) != 2 || strings.ToLower(tokenParts[0]) != "bearer" {
            http.Error(w, "Unauthorized: Format token tidak valid", http.StatusUnauthorized)
            return
        }

        tokenString := tokenParts[1]
        
        claims, err := utils.ValidateJWT(tokenString)
        if err != nil {
            http.Error(w, "Unauthorized: Token tidak valid atau kadaluarsa", http.StatusUnauthorized)
            return
        }
        
        // Simpan username di context
        ctx := context.WithValue(r.Context(), "username", claims.Username)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}