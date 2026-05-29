package handler

import (
	"auth-service/internal/domain"
	"encoding/json"
	"fmt"
	"net/http"
)

type Handler struct{
	authService domain.AuthService
}
func NewHandler(authService domain.AuthService) *Handler {
	return &Handler{
		authService: authService,
	}
}

type request struct{
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler)Register(w http.ResponseWriter, r *http.Request)  {
	
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return 
	}
	var req request
	if err:= json.NewDecoder(r.Body).Decode(&req); err!=nil{
		http.Error(w,"Bad Request",http.StatusBadRequest)
		return
	}

	if err:= h.authService.Register(r.Context(),req.Username,req.Password);err!=nil{
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("User registered successfully"))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	token, err := h.authService.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func (h *Handler) Validate(w http.ResponseWriter, r *http.Request) {
	tokenStr := r.Header.Get("Authorization")
	if tokenStr == "" {
		http.Error(w, "Missing token", http.StatusUnauthorized)
		return
	}
	fmt.Println("Token:",tokenStr)

	username, err := h.authService.ValidateToken(r.Context(), tokenStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "valid", "username": username})
}