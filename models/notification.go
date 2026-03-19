package models

import "time"

type Notification struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Type        string    `json:"type"`
	ReferenceID int       `json:"reference_id"`
	IsRead      bool      `json:"is_read"`
	CreatedAt   time.Time `json:"created_at"`
}

type NotificationResponse struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Type        string    `json:"type"`
	ReferenceID int       `json:"reference_id"`
	IsRead      bool      `json:"is_read"`
	CreatedAt   time.Time `json:"created_at"`
}

// Notification types
const (
	NotificationTypeFollow = "follow"
	NotificationTypeLike  = "like"
)

type CreateNotificationRequest struct {
	UserID      int    `json:"user_id"`
	Type        string `json:"type"`
	ReferenceID int    `json:"reference_id"`
}
