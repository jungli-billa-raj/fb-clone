package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"fb-clone/handlers"
	"fb-clone/models"
	"fb-clone/repository"
)

func TestFollowEndpoint(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create users (mock user ID 1 will be used as follower)
	_, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Errorf("Expected no error creating user1, got %v", err)
		return
	}
	
	user2, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "Jane Smith",
		Email:    "jane@example.com",
		Password: "password456",
	})
	if err != nil {
		t.Errorf("Expected no error creating user2, got %v", err)
		return
	}
	
	// Prepare request body
	followReq := models.FollowRequest{
		FollowingID: user2.ID,
	}
	
	body, _ := json.Marshal(followReq)
	req := httptest.NewRequest("POST", "/follow", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handlers.FollowHandler(w, req)
	
	if status := w.Code; status != http.StatusCreated {
		t.Errorf("Expected status code %v, got %v", http.StatusCreated, status)
	}
	
	var follow models.Follow
	err = json.Unmarshal(w.Body.Bytes(), &follow)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}
	
	if follow.FollowerID != 1 {
		t.Errorf("Expected follower ID 1 (mock), got %d", follow.FollowerID)
	}
	
	if follow.FollowingID != user2.ID {
		t.Errorf("Expected following ID %d, got %d", user2.ID, follow.FollowingID)
	}
}

func TestFollowDuplicate(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create users
	_, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Errorf("Expected no error creating user1, got %v", err)
		return
	}
	
	user2, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "Jane Smith",
		Email:    "jane@example.com",
		Password: "password456",
	})
	if err != nil {
		t.Errorf("Expected no error creating user2, got %v", err)
		return
	}
	
	// First follow request
	followReq := models.FollowRequest{
		FollowingID: user2.ID,
	}
	
	body, _ := json.Marshal(followReq)
	req1 := httptest.NewRequest("POST", "/follow", bytes.NewBuffer(body))
	req1.Header.Set("Content-Type", "application/json")
	
	w1 := httptest.NewRecorder()
	handlers.FollowHandler(w1, req1)
	
	if status := w1.Code; status != http.StatusCreated {
		t.Errorf("Expected first request to succeed with status %v, got %v", http.StatusCreated, status)
	}
	
	// Second follow request (should fail)
	req2 := httptest.NewRequest("POST", "/follow", bytes.NewBuffer(body))
	req2.Header.Set("Content-Type", "application/json")
	
	w2 := httptest.NewRecorder()
	handlers.FollowHandler(w2, req2)
	
	if status := w2.Code; status != http.StatusConflict {
		t.Errorf("Expected status code %v for duplicate follow, got %v", http.StatusConflict, status)
	}
}

func TestFollowSelf(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create user
	user1, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Errorf("Expected no error creating user1, got %v", err)
		return
	}
	
	// Try to follow yourself
	followReq := models.FollowRequest{
		FollowingID: user1.ID,
	}
	
	body, _ := json.Marshal(followReq)
	req := httptest.NewRequest("POST", "/follow", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handlers.FollowHandler(w, req)
	
	if status := w.Code; status != http.StatusBadRequest {
		t.Errorf("Expected status code %v for self follow, got %v", http.StatusBadRequest, status)
	}
}

func TestUnfollowEndpoint(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create users
	_, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Errorf("Expected no error creating user1, got %v", err)
		return
	}
	
	user2, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "Jane Smith",
		Email:    "jane@example.com",
		Password: "password456",
	})
	if err != nil {
		t.Errorf("Expected no error creating user2, got %v", err)
		return
	}
	
	// First follow the user
	followReq := models.FollowRequest{
		FollowingID: user2.ID,
	}
	
	_, err = repository.FollowUser(1, followReq)
	if err != nil {
		t.Errorf("Expected no error following user, got %v", err)
		return
	}
	
	// Now unfollow
	body, _ := json.Marshal(followReq)
	req := httptest.NewRequest("POST", "/unfollow", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handlers.UnfollowHandler(w, req)
	
	if status := w.Code; status != http.StatusNoContent {
		t.Errorf("Expected status code %v, got %v", http.StatusNoContent, status)
	}
}

func TestUnfollowNotFollowing(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create users
	_, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Errorf("Expected no error creating user1, got %v", err)
		return
	}
	
	user2, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "Jane Smith",
		Email:    "jane@example.com",
		Password: "password456",
	})
	if err != nil {
		t.Errorf("Expected no error creating user2, got %v", err)
		return
	}
	
	// Try to unfollow without following first
	followReq := models.FollowRequest{
		FollowingID: user2.ID,
	}
	
	body, _ := json.Marshal(followReq)
	req := httptest.NewRequest("POST", "/unfollow", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handlers.UnfollowHandler(w, req)
	
	if status := w.Code; status != http.StatusBadRequest {
		t.Errorf("Expected status code %v for not following, got %v", http.StatusBadRequest, status)
	}
}
