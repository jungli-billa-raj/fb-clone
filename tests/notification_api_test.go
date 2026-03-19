package tests

import (
	"encoding/json"
	"fb-clone/handlers"
	"fb-clone/models"
	"fb-clone/repository"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetNotificationsAPI(t *testing.T) {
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

	// Test getting user1's notifications via API
	req := httptest.NewRequest("GET", "/notifications", nil)
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.GetNotificationsHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var notifications []*models.Notification
	err = json.Unmarshal(w.Body.Bytes(), &notifications)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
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

func TestGetNotificationsAPIEmpty(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user first
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	_, err := repository.CreateUser(userReq)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Test getting user notifications via API (should be empty)
	req := httptest.NewRequest("GET", "/notifications", nil)
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.GetNotificationsHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var notifications []*models.Notification
	err = json.Unmarshal(w.Body.Bytes(), &notifications)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
		return
	}

	if len(notifications) != 0 {
		t.Errorf("Expected 0 notifications, got %d", len(notifications))
	}
}

func TestGetNotificationsAPIInvalidUserID(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Test with invalid user ID in header
	req := httptest.NewRequest("GET", "/notifications", nil)
	req.Header.Set("X-User-ID", "0")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.GetNotificationsHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetNotificationsAPIMissingUserID(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Test with missing user ID header
	req := httptest.NewRequest("GET", "/notifications", nil)

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.GetNotificationsHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
