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

func TestCreateCommentAPI(t *testing.T) {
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

	// Test creating a comment via API
	commentReq := models.CreateCommentRequest{
		PostID:  post.ID,
		Content: "This is a test comment",
	}

	reqBody, _ := json.Marshal(commentReq)
	req := httptest.NewRequest("POST", "/comments", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.CreateCommentHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	// Parse response
	var responseComment models.Comment
	err = json.Unmarshal(w.Body.Bytes(), &responseComment)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
		return
	}

	if responseComment.UserID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, responseComment.UserID)
	}

	if responseComment.PostID != post.ID {
		t.Errorf("Expected post ID %d, got %d", post.ID, responseComment.PostID)
	}

	if responseComment.Content != commentReq.Content {
		t.Errorf("Expected content %q, got %q", commentReq.Content, responseComment.Content)
	}
}

func TestCreateCommentAPIValidation(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Test with invalid JSON
	req := httptest.NewRequest("POST", "/comments", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.CreateCommentHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	// Test with empty content
	commentReq := models.CreateCommentRequest{
		PostID:  1,
		Content: "",
	}

	reqBody, _ := json.Marshal(commentReq)
	req = httptest.NewRequest("POST", "/comments", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "1")

	w = httptest.NewRecorder()
	handler = http.HandlerFunc(handlers.CreateCommentHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	// Test with invalid post ID
	commentReq.PostID = 0
	commentReq.Content = "Valid content"

	reqBody, _ = json.Marshal(commentReq)
	req = httptest.NewRequest("POST", "/comments", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "1")

	w = httptest.NewRecorder()
	handler = http.HandlerFunc(handlers.CreateCommentHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetPostCommentsAPI(t *testing.T) {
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

	// Create a post
	postReq := models.CreatePostRequest{
		Content: "Test post content",
	}
	post, err := repository.CreatePost(user1.ID, postReq)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	// Create comments via repository first
	comment1Req := models.CreateCommentRequest{
		PostID:  post.ID,
		Content: "First comment",
	}

	comment2Req := models.CreateCommentRequest{
		PostID:  post.ID,
		Content: "Second comment",
	}

	_, err = repository.CreateComment(user1.ID, comment1Req)
	if err != nil {
		t.Fatalf("Failed to create first comment: %v", err)
	}

	_, err = repository.CreateComment(user2.ID, comment2Req)
	if err != nil {
		t.Fatalf("Failed to create second comment: %v", err)
	}

	// Test getting post comments via API
	req := httptest.NewRequest("GET", "/posts/"+fmt.Sprintf("%d", post.ID)+"/comments", nil)
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.GetPostCommentsHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var comments []*models.Comment
	err = json.Unmarshal(w.Body.Bytes(), &comments)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
		return
	}

	if len(comments) != 2 {
		t.Errorf("Expected 2 comments, got %d", len(comments))
	}

	// Verify comments are ordered by time (oldest first)
	if comments[0].CreatedAt.After(comments[1].CreatedAt) {
		t.Error("Comments should be ordered by created_at (oldest first)")
	}

	// Verify both comments are present
	commentContents := make(map[string]bool)
	for _, comment := range comments {
		commentContents[comment.Content] = true
	}

	if !commentContents["First comment"] {
		t.Error("Expected first comment to be present")
	}

	if !commentContents["Second comment"] {
		t.Error("Expected second comment to be present")
	}
}

func TestGetPostCommentsAPIEmpty(t *testing.T) {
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

	// Test getting post comments via API (should be empty)
	req := httptest.NewRequest("GET", "/posts/"+fmt.Sprintf("%d", post.ID)+"/comments", nil)
	req.Header.Set("X-User-ID", "1")

	w := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.GetPostCommentsHandler)
	handler.ServeHTTP(w, req)

	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var comments []*models.Comment
	err = json.Unmarshal(w.Body.Bytes(), &comments)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
		return
	}

	if len(comments) != 0 {
		t.Errorf("Expected 0 comments, got %d", len(comments))
	}
}
