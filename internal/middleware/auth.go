package middleware

import (
	"encoding/json"
	"log"
	"net/http"
)

// Auth проверяет X-API-Key и логирует метод + путь
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Логирую метод и путь
		log.Printf("%s %s", r.Method, r.URL.Path)

		key := r.Header.Get("X-API-Key")
		if key != "secret123" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}
