package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"fb-clone/handlers"
	"fb-clone/models"
	"fb-clone/repository"
)

func TestFeedEndpoint(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()
	
	// Create users (mock user ID 1 will be used as the feed viewer)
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
	
	user3, err := repository.CreateUser(models.CreateUserRequest{
		Name:     "Bob Johnson",
		Email:    "bob@example.com",
		Password: "password789",
	})
	if err != nil {
		t.Errorf("Expected no error creating user3, got %v", err)
		return
	}
	
	// User1 follows User2
	followReq := models.FollowRequest{
		FollowingID: user2.ID,
	}
	_, err = repository.FollowUser(1, followReq)
	if err != nil {
		t.Errorf("Expected no error following user2, got %v", err)
		return
	}
	
	// Create posts by different users with delays
	post1, err := repository.CreatePost(user2.ID, models.CreatePostRequest{Content: "Post by followed user"})
	if err != nil {
		t.Errorf("Expected no error creating post1, got %v", err)
		return
	}
	
	time.Sleep(10 * time.Millisecond)
	
	_, err = repository.CreatePost(user3.ID, models.CreatePostRequest{Content: "Post by non-followed user"})
	if err != nil {
		t.Errorf("Expected no error creating post2, got %v", err)
		return
	}
	
	time.Sleep(10 * time.Millisecond)
	
	post3, err := repository.CreatePost(user2.ID, models.CreatePostRequest{Content: "Another post by followed user"})
	if err != nil {
		t.Errorf("Expected no error creating post3, got %v", err)
		return
	}
	
	// Make GET request to feed endpoint
	req := httptest.NewRequest("GET", "/feed", nil)
	w := httptest.NewRecorder()
	
	handlers.FeedHandler(w, req)
	
	if status := w.Code; status != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, status)
	}
	
	var feed models.FeedResponse
	err = json.Unmarshal(w.Body.Bytes(), &feed)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}
	
	// Should only show posts from followed users (user2)
	if len(feed.Posts) != 2 {
		t.Errorf("Expected 2 posts in feed, got %d", len(feed.Posts))
		return
	}
	
	// Check that posts are from followed user only
	for _, post := range feed.Posts {
		if post.UserID != user2.ID {
			t.Errorf("Expected all posts to be from user2 (ID %d), got post from user ID %d", user2.ID, post.UserID)
		}
	}
	
	// Check that posts are sorted by latest (newest first)
	if feed.Posts[0].ID != post3.ID {
		t.Errorf("Expected first post to be post3 (ID %d), got post with ID %d", post3.ID, feed.Posts[0].ID)
	}
	
	if feed.Posts[1].ID != post1.ID {
		t.Errorf("Expected second post to be post1 (ID %d), got post with ID %d", post1.ID, feed.Posts[1].ID)
	}
	
	// Check that user info is included
	if feed.Posts[0].UserName != user2.Name {
		t.Errorf("Expected user name %q, got %q", user2.Name, feed.Posts[0].UserName)
	}
	
	if feed.Posts[0].UserEmail != user2.Email {
		t.Errorf("Expected user email %q, got %q", user2.Email, feed.Posts[0].UserEmail)
	}
}

func TestFeedEndpointNoFollows(t *testing.T) {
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
	
	// User1 doesn't follow anyone
	
	// Create posts by other users
	_, err = repository.CreatePost(user2.ID, models.CreatePostRequest{Content: "Post by non-followed user"})
	if err != nil {
		t.Errorf("Expected no error creating post, got %v", err)
		return
	}
	
	// Make GET request to feed endpoint
	req := httptest.NewRequest("GET", "/feed", nil)
	w := httptest.NewRecorder()
	
	handlers.FeedHandler(w, req)
	
	if status := w.Code; status != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, status)
	}
	
	var feed models.FeedResponse
	err = json.Unmarshal(w.Body.Bytes(), &feed)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}
	
	// Should be empty since user doesn't follow anyone
	if len(feed.Posts) != 0 {
		t.Errorf("Expected 0 posts in feed, got %d", len(feed.Posts))
	}
}

func TestFeedEndpointEmpty(t *testing.T) {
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
	
	// User1 follows User2
	followReq := models.FollowRequest{
		FollowingID: user2.ID,
	}
	_, err = repository.FollowUser(1, followReq)
	if err != nil {
		t.Errorf("Expected no error following user2, got %v", err)
		return
	}
	
	// No posts created
	
	// Make GET request to feed endpoint
	req := httptest.NewRequest("GET", "/feed", nil)
	w := httptest.NewRecorder()
	
	handlers.FeedHandler(w, req)
	
	if status := w.Code; status != http.StatusOK {
		t.Errorf("Expected status code %v, got %v", http.StatusOK, status)
	}
	
	var feed models.FeedResponse
	err = json.Unmarshal(w.Body.Bytes(), &feed)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		return
	}
	
	// Should be empty since no posts exist
	if len(feed.Posts) != 0 {
		t.Errorf("Expected 0 posts in feed, got %d", len(feed.Posts))
	}
}
