package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"fb-clone/handlers"
	"fb-clone/models"
	"fb-clone/repository"
)

func TestCreatePostEndpoint(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create a user first (mock user ID 1 will be used in handler)
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	
	_, err := repository.CreateUser(userReq)
	if err != nil {
		t.Errorf("Expected no error creating user, got %v", err)
		return
	}
	
	// Prepare request body
	postReq := models.CreatePostRequest{
		Content: "This is my first post!",
	}
	
	body, _ := json.Marshal(postReq)
	req := httptest.NewRequest("POST", "/posts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handlers.CreatePostHandler(w, req)
	
	if status := w.Code; status != http.StatusCreated {
		t.Errorf("Expected status code %v, got %v", http.StatusCreated, status)
	}
	
	var post models.Post
	err = json.Unmarshal(w.Body.Bytes(), &post)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}
	
	if post.Content != postReq.Content {
		t.Errorf("Expected content %q, got %q", postReq.Content, post.Content)
	}
	
	if post.UserID != 1 {
		t.Errorf("Expected user ID 1 (mock), got %d", post.UserID)
	}
	
	if post.ID <= 0 {
		t.Errorf("Expected positive ID, got %d", post.ID)
	}
}

func TestCreatePostEmptyContent(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Prepare request body with empty content
	postReq := models.CreatePostRequest{
		Content: "",
	}
	
	body, _ := json.Marshal(postReq)
	req := httptest.NewRequest("POST", "/posts", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handlers.CreatePostHandler(w, req)
	
	if status := w.Code; status != http.StatusBadRequest {
		t.Errorf("Expected status code %v for empty content, got %v", http.StatusBadRequest, status)
	}
}

func TestGetPostsEndpoint(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create users
	user1, _ := repository.CreateUser(models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	})
	
	user2, _ := repository.CreateUser(models.CreateUserRequest{
		Name:     "Jane Smith",
		Email:    "jane@example.com",
		Password: "password456",
	})
	
	// Create posts with delay to ensure different timestamps
	post1, _ := repository.CreatePost(user1.ID, models.CreatePostRequest{Content: "First post"})
	time.Sleep(10 * time.Millisecond)
	
	post2, _ := repository.CreatePost(user2.ID, models.CreatePostRequest{Content: "Second post"})
	time.Sleep(10 * time.Millisecond)
	
	post3, _ := repository.CreatePost(user1.ID, models.CreatePostRequest{Content: "Third post"})
	
	// Make GET request
	req := httptest.NewRequest("GET", "/posts", nil)
	w := httptest.NewRecorder()
	
	handlers.GetPostsHandler(w, req)
	
	if status := w.Code; status != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, status)
	}
	
	var posts []models.Post
	err := json.Unmarshal(w.Body.Bytes(), &posts)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}
	
	if len(posts) != 3 {
		t.Errorf("Expected 3 posts, got %d", len(posts))
		return
	}
	
	// Check that posts are sorted by latest (newest first)
	if posts[0].ID != post3.ID {
		t.Errorf("Expected first post to be post3 (ID %d), got post with ID %d", post3.ID, posts[0].ID)
	}
	
	if posts[1].ID != post2.ID {
		t.Errorf("Expected second post to be post2 (ID %d), got post with ID %d", post2.ID, posts[1].ID)
	}
	
	if posts[2].ID != post1.ID {
		t.Errorf("Expected third post to be post1 (ID %d), got post with ID %d", post1.ID, posts[2].ID)
	}
	
	// Check that posts are linked to correct users
	if posts[0].UserID != user1.ID {
		t.Errorf("Expected first post to belong to user1 (ID %d), got user ID %d", user1.ID, posts[0].UserID)
	}
	
	if posts[1].UserID != user2.ID {
		t.Errorf("Expected second post to belong to user2 (ID %d), got user ID %d", user2.ID, posts[1].UserID)
	}
}

func TestGetPostsEmpty(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Make GET request when no posts exist
	req := httptest.NewRequest("GET", "/posts", nil)
	w := httptest.NewRecorder()
	
	handlers.GetPostsHandler(w, req)
	
	if status := w.Code; status != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, status)
	}
	
	var posts []models.Post
	err := json.Unmarshal(w.Body.Bytes(), &posts)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}
	
	if len(posts) != 0 {
		t.Errorf("Expected 0 posts, got %d", len(posts))
	}
}
