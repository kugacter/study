package query

import (
	"context"
	"ecom/notification-service/internal/core/domain"
	"ecom/notification-service/internal/core/port"
	"github.com/google/uuid"
)

type GetNotificationByIDHandler struct {
	repo port.NotificationRepository
}

func NewGetNotificationByIDHandler(repo port.NotificationRepository) *GetNotificationByIDHandler {
	return &GetNotificationByIDHandler{repo: repo}
}

func (h *GetNotificationByIDHandler) Handle(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	return h.repo.FindByID(ctx, id)
}
