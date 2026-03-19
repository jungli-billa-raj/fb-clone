package repository

import (
	"fb-clone/models"
	"fmt"
	"sort"
	"time"
)

// In-memory storage for notifications (will be replaced with real DB later)
var notifications = make(map[int]*models.Notification)
var nextNotificationID = 1

func CreateNotification(req models.CreateNotificationRequest) (*models.Notification, error) {
	// Validate input
	if req.UserID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	if req.Type != models.NotificationTypeFollow && req.Type != models.NotificationTypeLike {
		return nil, fmt.Errorf("invalid notification type")
	}

	if req.ReferenceID <= 0 {
		return nil, fmt.Errorf("invalid reference ID")
	}

	// Create notification
	notification := &models.Notification{
		ID:          nextNotificationID,
		UserID:      req.UserID,
		Type:        req.Type,
		ReferenceID:  req.ReferenceID,
		IsRead:      false,
		CreatedAt:   time.Now(),
	}

	// Store notification
	notifications[nextNotificationID] = notification
	nextNotificationID++

	return notification, nil
}

func GetUserNotifications(userID int) ([]*models.Notification, error) {
	// Validate input
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	var userNotifications []*models.Notification

	// Iterate through all notifications and find ones for this user
	for _, notification := range notifications {
		if notification.UserID == userID {
			userNotifications = append(userNotifications, notification)
		}
	}

	// Sort notifications by CreatedAt (newest first)
	sort.Slice(userNotifications, func(i, j int) bool {
		return userNotifications[i].CreatedAt.After(userNotifications[j].CreatedAt)
	})

	return userNotifications, nil
}

func MarkNotificationAsRead(notificationID int) error {
	// Validate input
	if notificationID <= 0 {
		return fmt.Errorf("invalid notification ID")
	}

	// Find notification
	notification, exists := notifications[notificationID]
	if !exists {
		return fmt.Errorf("notification not found")
	}

	// Mark as read
	notification.IsRead = true

	return nil
}
