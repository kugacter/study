package command

import (
	"context"
	"ecom/notification-service/internal/core/domain"
	"ecom/notification-service/internal/core/port"
	"time"

	"github.com/google/uuid"
)

type SendNotificationHandler struct {
	repo port.NotificationRepository
	// Add external clients for email/sms here
}

func NewSendNotificationHandler(repo port.NotificationRepository) *SendNotificationHandler {
	return &SendNotificationHandler{repo: repo}
}

type SendNotificationCommand struct {
	Recipient string
	Channel   domain.NotificationChannel
	Subject   string
	Body      string
}

func (h *SendNotificationHandler) Handle(ctx context.Context, cmd SendNotificationCommand) (*domain.Notification, error) {
	notification := &domain.Notification{
		ID:        uuid.New(),
		Recipient: cmd.Recipient,
		Channel:   cmd.Channel,
		Subject:   cmd.Subject,
		Body:      cmd.Body,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
	}

	// In a real app, here you would call an external email/SMS service
	// For now, we just save the notification record.
	if err := h.repo.Save(ctx, notification); err != nil {
		return nil, err
	}

	return notification, nil
}
