package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"ecom/users-service/internal/core/command"
	"ecom/users-service/internal/core/query"

	"github.com/google/uuid"
)

type UserHTTPHandler struct {
	createUserHandler *command.CreateUserHandler
	loginUserHandler  *command.LoginUserHandler
	getUserHandler    *query.GetUserByIDHandler
}

func NewUserHTTPHandler(
	createUserHandler *command.CreateUserHandler,
	loginUserHandler *command.LoginUserHandler,
	getUserHandler *query.GetUserByIDHandler,
) *UserHTTPHandler {
	return &UserHTTPHandler{
		createUserHandler: createUserHandler,
		loginUserHandler:  loginUserHandler,
		getUserHandler:    getUserHandler,
	}
}

func (h *UserHTTPHandler) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var cmd command.CreateUserCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.createUserHandler.Handle(r.Context(), cmd)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHTTPHandler) HandleLoginUser(w http.ResponseWriter, r *http.Request) {
	var cmd command.LoginUserCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	token, err := h.loginUserHandler.Handle(r.Context(), cmd)
	if err != nil {
		if err == command.ErrInvalidCredentials {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Failed to login", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func (h *UserHTTPHandler) HandleGetUser(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID: "+err.Error(), http.StatusBadRequest)
		return
	}

	user, err := h.getUserHandler.Handle(r.Context(), id)
	if err != nil {
		http.Error(w, "Failed to get user", http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
