package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// UserHandler обрабатывает /user
type UserHandler struct{}

// NewUserHandler конструктор
func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// Register регистрирует путь /user
func (h *UserHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/user", h.user)
}

func (h *UserHandler) user(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		h.handleGet(w, r)
	case http.MethodPost:
		h.handlePost(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
	}
}

// GET /user?id=123
// 200 -> {"user_id":123}
// 400 -> {"error":"invalid id"}
func (h *UserHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid id"})
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid id"})
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]int{"user_id": id})
}

// POST /user   body: {"name":"Alice"}
// 201 -> {"created":"Alice"}
// 400 -> {"error":"invalid name"}
func (h *UserHandler) handlePost(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Name string `json:"name"`
	}

	// читаем JSON
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		fmt.Println("Decode error:", err) // лог на сервер
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid name"})
		return
	}

	fmt.Println("Received name:", payload.Name) // лог на сервер

	if payload.Name == "" {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid name"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"created": payload.Name})
}
