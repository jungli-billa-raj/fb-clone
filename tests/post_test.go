package tests

import (
	"fb-clone/models"
	"fb-clone/repository"
	"testing"
	"time"
)

func TestCreatePost(t *testing.T) {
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
		t.Errorf("Expected no error creating user, got %v", err)
		return
	}

	// Create post
	postReq := models.CreatePostRequest{
		Content: "This is my first post!",
	}

	post, err := repository.CreatePost(user.ID, postReq)

	if err != nil {
		t.Errorf("Expected no error creating post, got %v", err)
		return
	}

	if post == nil {
		t.Error("Expected non-nil post")
		return
	}

	if post.Content != postReq.Content {
		t.Errorf("Expected content %q, got %q", postReq.Content, post.Content)
	}

	if post.UserID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, post.UserID)
	}

	if post.ID <= 0 {
		t.Errorf("Expected positive ID, got %d", post.ID)
	}
}

func TestGetPosts(t *testing.T) {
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
		t.Errorf("Expected no error creating user1, got %v", err)
		return
	}

	user2Req := models.CreateUserRequest{
		Name:     "Jane Smith",
		Email:    "jane@example.com",
		Password: "password456",
	}

	user2, err := repository.CreateUser(user2Req)
	if err != nil {
		t.Errorf("Expected no error creating user2, got %v", err)
		return
	}

	// Create posts with delay to ensure different timestamps
	post1, err := repository.CreatePost(user1.ID, models.CreatePostRequest{Content: "First post"})
	if err != nil {
		t.Errorf("Expected no error creating post1, got %v", err)
		return
	}

	time.Sleep(10 * time.Millisecond) // Small delay for timestamp difference

	post2, err := repository.CreatePost(user2.ID, models.CreatePostRequest{Content: "Second post"})
	if err != nil {
		t.Errorf("Expected no error creating post2, got %v", err)
		return
	}

	time.Sleep(10 * time.Millisecond)

	post3, err := repository.CreatePost(user1.ID, models.CreatePostRequest{Content: "Third post"})
	if err != nil {
		t.Errorf("Expected no error creating post3, got %v", err)
		return
	}

	// Get all posts
	posts, err := repository.GetPosts()
	if err != nil {
		t.Errorf("Expected no error getting posts, got %v", err)
		return
	}

	if len(posts) != 3 {
		t.Errorf("Expected 3 posts, got %d", len(posts))
		return
	}

	// Check that posts are sorted by latest (newest first)
	// post3 should be first, then post2, then post1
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
