package services

import (
	"fb-clone/models"
	"fb-clone/repository"
	"fmt"
)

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

	notification, err := repository.CreateNotification(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	return notification, nil
}

func GetUserNotifications(userID int) ([]*models.Notification, error) {
	// Validate input
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	notifications, err := repository.GetUserNotifications(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user notifications: %w", err)
	}

	return notifications, nil
}

func MarkNotificationAsRead(notificationID int) error {
	// Validate input
	if notificationID <= 0 {
		return fmt.Errorf("invalid notification ID")
	}

	err := repository.MarkNotificationAsRead(notificationID)
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	return nil
}

// Helper functions to create notifications for specific events

func CreateFollowNotification(userID, followerID int) error {
	req := models.CreateNotificationRequest{
		UserID:      userID,
		Type:        models.NotificationTypeFollow,
		ReferenceID:  followerID,
	}

	_, err := CreateNotification(req)
	if err != nil {
		return fmt.Errorf("failed to create follow notification: %w", err)
	}

	return nil
}

func CreateLikeNotification(userID, postID int) error {
	req := models.CreateNotificationRequest{
		UserID:      userID,
		Type:        models.NotificationTypeLike,
		ReferenceID:  postID,
	}

	_, err := CreateNotification(req)
	if err != nil {
		return fmt.Errorf("failed to create like notification: %w", err)
	}

	return nil
}
