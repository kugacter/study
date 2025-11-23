package query

import (
	"context"
	"ecom/users-service/internal/core/domain"
	"ecom/users-service/internal/core/port"
	"github.com/google/uuid"
)

type GetUserByIDHandler struct {
	repo port.UserRepository
}

func NewGetUserByIDHandler(repo port.UserRepository) *GetUserByIDHandler {
	return &GetUserByIDHandler{repo: repo}
}

func (h *GetUserByIDHandler) Handle(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return h.repo.FindByID(ctx, id)
}
