package tests

import (
	"fb-clone/models"
	"fb-clone/repository"
	"testing"
)

func TestCreateNotification(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	user, err := repository.CreateUser(userReq)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Test creating a follow notification
	notificationReq := models.CreateNotificationRequest{
		UserID:      user.ID,
		Type:        models.NotificationTypeFollow,
		ReferenceID: 123, // follower user ID
	}

	notification, err := repository.CreateNotification(notificationReq)
	if err != nil {
		t.Errorf("Expected no error creating notification, got %v", err)
		return
	}

	if notification == nil {
		t.Error("Expected non-nil notification")
		return
	}

	if notification.UserID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, notification.UserID)
	}

	if notification.Type != models.NotificationTypeFollow {
		t.Errorf("Expected type %q, got %q", models.NotificationTypeFollow, notification.Type)
	}

	if notification.ReferenceID != 123 {
		t.Errorf("Expected reference ID %d, got %d", 123, notification.ReferenceID)
	}

	if notification.IsRead != false {
		t.Errorf("Expected is_read to be false, got %v", notification.IsRead)
	}

	if notification.ID <= 0 {
		t.Errorf("Expected positive ID, got %d", notification.ID)
	}
}

func TestCreateNotificationInvalidType(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	user, err := repository.CreateUser(userReq)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Test creating a notification with invalid type
	notificationReq := models.CreateNotificationRequest{
		UserID:      user.ID,
		Type:        "invalid_type",
		ReferenceID: 123,
	}

	_, err = repository.CreateNotification(notificationReq)
	if err == nil {
		t.Error("Expected error for invalid notification type, got nil")
	}
}

func TestCreateNotificationInvalidUserID(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Test creating a notification with invalid user ID
	notificationReq := models.CreateNotificationRequest{
		UserID:      0,
		Type:        models.NotificationTypeFollow,
		ReferenceID: 123,
	}

	_, err := repository.CreateNotification(notificationReq)
	if err == nil {
		t.Error("Expected error for invalid user ID, got nil")
	}
}

func TestGetUserNotifications(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create users
	user1Req := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	user1, err := repository.CreateUser(user1Req)
	if err != nil {
		t.Fatalf("Failed to create user1: %v", err)
	}

	user2Req := models.CreateUserRequest{
		Name:     "Jane Smith",
		Email:    "jane@example.com",
		Password: "password123",
	}
	user2, err := repository.CreateUser(user2Req)
	if err != nil {
		t.Fatalf("Failed to create user2: %v", err)
	}

	// Create notifications for user1
	notification1Req := models.CreateNotificationRequest{
		UserID:      user1.ID,
		Type:        models.NotificationTypeFollow,
		ReferenceID: 123,
	}

	notification2Req := models.CreateNotificationRequest{
		UserID:      user1.ID,
		Type:        models.NotificationTypeLike,
		ReferenceID: 456,
	}

	// Create notification for user2 (should not appear in user1's notifications)
	notification3Req := models.CreateNotificationRequest{
		UserID:      user2.ID,
		Type:        models.NotificationTypeFollow,
		ReferenceID: 789,
	}

	_, err = repository.CreateNotification(notification1Req)
	if err != nil {
		t.Fatalf("Failed to create first notification: %v", err)
	}

	_, err = repository.CreateNotification(notification2Req)
	if err != nil {
		t.Fatalf("Failed to create second notification: %v", err)
	}

	_, err = repository.CreateNotification(notification3Req)
	if err != nil {
		t.Fatalf("Failed to create third notification: %v", err)
	}

	// Get user1's notifications
	notifications, err := repository.GetUserNotifications(user1.ID)
	if err != nil {
		t.Errorf("Expected no error getting user notifications, got %v", err)
		return
	}

	if len(notifications) != 2 {
		t.Errorf("Expected 2 notifications, got %d", len(notifications))
	}

	// Verify notifications are sorted by latest (newest first)
	if notifications[0].CreatedAt.Before(notifications[1].CreatedAt) {
		t.Error("Notifications should be sorted by created_at (newest first)")
	}

	// Verify both notifications are present
	notificationTypes := make(map[string]bool)
	for _, notification := range notifications {
		notificationTypes[notification.Type] = true
	}

	if !notificationTypes[models.NotificationTypeFollow] {
		t.Error("Expected follow notification to be present")
	}

	if !notificationTypes[models.NotificationTypeLike] {
		t.Error("Expected like notification to be present")
	}

	// Verify all notifications belong to user1
	for _, notification := range notifications {
		if notification.UserID != user1.ID {
			t.Errorf("Expected notification to belong to user1, got user ID %d", notification.UserID)
		}
	}
}

func TestGetUserNotificationsEmpty(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	user, err := repository.CreateUser(userReq)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Get user notifications (should be empty)
	notifications, err := repository.GetUserNotifications(user.ID)
	if err != nil {
		t.Errorf("Expected no error getting user notifications, got %v", err)
		return
	}

	if len(notifications) != 0 {
		t.Errorf("Expected 0 notifications, got %d", len(notifications))
	}
}

func TestGetUserNotificationsInvalidUserID(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Try to get notifications for invalid user ID
	notifications, err := repository.GetUserNotifications(0)
	if err == nil {
		t.Error("Expected error for invalid user ID, got nil")
	}

	if notifications != nil {
		t.Error("Expected nil notifications for invalid user ID")
	}
}

func TestMarkNotificationAsRead(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	user, err := repository.CreateUser(userReq)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Create a notification
	notificationReq := models.CreateNotificationRequest{
		UserID:      user.ID,
		Type:        models.NotificationTypeFollow,
		ReferenceID: 123,
	}

	notification, err := repository.CreateNotification(notificationReq)
	if err != nil {
		t.Fatalf("Failed to create notification: %v", err)
	}

	// Verify notification is unread
	if notification.IsRead != false {
		t.Errorf("Expected notification to be unread initially, got %v", notification.IsRead)
	}

	// Mark notification as read
	err = repository.MarkNotificationAsRead(notification.ID)
	if err != nil {
		t.Errorf("Expected no error marking notification as read, got %v", err)
		return
	}

	// Get updated notification
	notifications, err := repository.GetUserNotifications(user.ID)
	if err != nil {
		t.Fatalf("Failed to get user notifications: %v", err)
	}

	if len(notifications) != 1 {
		t.Fatalf("Expected 1 notification, got %d", len(notifications))
	}

	if notifications[0].IsRead != true {
		t.Errorf("Expected notification to be marked as read, got %v", notifications[0].IsRead)
	}
}

func TestMarkNotificationAsReadInvalidID(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Try to mark non-existent notification as read
	err := repository.MarkNotificationAsRead(0)
	if err == nil {
		t.Error("Expected error for invalid notification ID, got nil")
	}
}
