package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"go-practice2/internal/handlers"
	"go-practice2/internal/middleware"
)

func main() {
	mux := http.NewServeMux()

	// Регистрирую обработчики
	userHandler := handlers.NewUserHandler()
	userHandler.Register(mux) // /user

	// Применяю middleware ко всем маршрутам
	handler := middleware.Auth(mux)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Println("Server running on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

// curl.exe -i -X POST -H "X-API-Key: secret123" -H "Content-Type: application/json" -d '{"name":"Alice"}' http://localhost:8080/user

// curl.exe -i -X POST -H "X-API-Key: secret123" -H "Content-Type: application/json" -d '{\"name\":\"Alice\"}' http://localhost:8080/user
