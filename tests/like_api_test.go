package tests

import (
	"bytes"
	"encoding/json"
	"fb-clone/handlers"
	"fb-clone/models"
	"fb-clone/repository"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLikePostAPI(t *testing.T) {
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

	// Create a post first
	postReq := models.CreatePostRequest{
		Content: "Test post content",
	}
	post, err := repository.CreatePost(user.ID, postReq)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	// Test liking a post via API
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	reqBody, _ := json.Marshal(likeReq)
	req := httptest.NewRequest("POST", "/like", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// For now, we'll use a mock user ID (in a real app, this would come from authentication)
	// We'll pass it as a header for testing
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.LikeHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	// Parse response
	var responseLike models.Like
	err = json.Unmarshal(w.Body.Bytes(), &responseLike)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
		return
	}

	if responseLike.UserID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, responseLike.UserID)
	}

	if responseLike.PostID != post.ID {
		t.Errorf("Expected post ID %d, got %d", post.ID, responseLike.PostID)
	}
}

func TestLikePostAPIValidation(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Test with invalid JSON
	req := httptest.NewRequest("POST", "/like", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.LikeHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUnlikePostAPI(t *testing.T) {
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

	// Create a post first
	postReq := models.CreatePostRequest{
		Content: "Test post content",
	}
	post, err := repository.CreatePost(user.ID, postReq)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	// First like the post
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}
	likeBody, _ := json.Marshal(likeReq)
	likeReqHTTP := httptest.NewRequest("POST", "/like", bytes.NewBuffer(likeBody))
	likeReqHTTP.Header.Set("Content-Type", "application/json")
	likeReqHTTP.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.LikeHandler)
	handler.ServeHTTP(w, likeReqHTTP)

	if w.Code != http.StatusCreated {
		t.Fatalf("Failed to like post first, got status %d", w.Code)
	}

	// Test unliking a post via API
	unlikeReq := models.LikeRequest{
		PostID: post.ID,
	}

	var req *http.Request
	reqBody, _ := json.Marshal(unlikeReq)
	req = httptest.NewRequest("POST", "/unlike", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "1")

	w = httptest.NewRecorder()
	handler = http.HandlerFunc(handlers.UnlikeHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
		return
	}

	if response["message"] != "Post unliked successfully" {
		t.Errorf("Expected success message, got %v", response)
	}
}

func TestGetPostLikesAPI(t *testing.T) {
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

	// Create a post first
	postReq := models.CreatePostRequest{
		Content: "Test post content",
	}
	post, err := repository.CreatePost(user.ID, postReq)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	// Test getting post likes via API
	req := httptest.NewRequest("GET", "/posts/"+fmt.Sprintf("%d", post.ID)+"/likes", nil)
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.GetPostLikesHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var likes []*models.Like
	err = json.Unmarshal(w.Body.Bytes(), &likes)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
		return
	}

	// Initially should be empty
	if len(likes) != 0 {
		t.Errorf("Expected 0 likes, got %d", len(likes))
	}
}
