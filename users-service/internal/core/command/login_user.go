package command

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"ecom/users-service/internal/core/port"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type LoginUserHandler struct {
	repo      port.UserRepository
	jwtSecret []byte
}

func NewLoginUserHandler(repo port.UserRepository, jwtSecret string) *LoginUserHandler {
	return &LoginUserHandler{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
	}
}

type LoginUserCommand struct {
	Email    string
	Password string
}

func (h *LoginUserHandler) Handle(ctx context.Context, cmd LoginUserCommand) (string, error) {
	user, err := h.repo.FindByEmail(ctx, cmd.Email)
	if err != nil {
		slog.Error("Failed to find user by email", "error", err)
		return "", err
	}
	if user == nil {
		return "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(cmd.Password)); err != nil {
		return "", ErrInvalidCredentials
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"eml": user.Email,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(h.jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
