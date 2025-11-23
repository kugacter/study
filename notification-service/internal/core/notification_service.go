package core

import (
	"context"
	"ecom/notification-service/internal/core/domain"
	"log"
	"time"
)

// NotificationService defines the core logic for sending notifications.
type NotificationService struct {
	// Add repository or external clients here if needed
}

func NewNotificationService() *NotificationService {
	return &NotificationService{}
}

// SendEmail simulates sending an email.
func (s *NotificationService) SendEmail(ctx context.Context, notification *domain.Notification) error {
	log.Printf("Simulating sending email to %s with subject '%s' and body '%s'",
		notification.Recipient, notification.Subject, notification.Body)

	// In a real scenario, integrate with an email sending API (e.g., SendGrid, Mailgun)
	// For now, just log and mark as sent.
	notification.Status = domain.StatusSent
	now := time.Now()
	notification.SentAt = &now

	log.Printf("Email sent successfully to %s", notification.Recipient)
	return nil
}

// SendSMS simulates sending an SMS.
func (s *NotificationService) SendSMS(ctx context.Context, notification *domain.Notification) error {
	log.Printf("Simulating sending SMS to %s with body '%s'",
		notification.Recipient, notification.Body)

	// In a real scenario, integrate with an SMS sending API (e.g., Twilio, Nexmo)
	// For now, just log and mark as sent.
	notification.Status = domain.StatusSent
	now := time.Now()
	notification.SentAt = &now

	log.Printf("SMS sent successfully to %s", notification.Recipient)
	return nil
}
