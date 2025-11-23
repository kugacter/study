package command

import (
	"context"
	"time"

	"ecom/users-service/internal/core/domain"
	"ecom/users-service/internal/core/port"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type CreateUserHandler struct {
	repo port.UserRepository
}

func NewCreateUserHandler(repo port.UserRepository) *CreateUserHandler {
	return &CreateUserHandler{repo: repo}
}

type CreateUserCommand struct {
	Username string
	Email    string
	Password string
}

func (h *CreateUserHandler) Handle(ctx context.Context, cmd CreateUserCommand) (*domain.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cmd.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		ID:           uuid.New(),
		Username:     cmd.Username,
		Email:        cmd.Email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := h.repo.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
