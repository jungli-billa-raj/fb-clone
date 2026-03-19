package tests

import (
	"fb-clone/models"
	"fb-clone/repository"
	"testing"
)

func TestCreateComment(t *testing.T) {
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

	// Test creating a comment
	commentReq := models.CreateCommentRequest{
		PostID:  post.ID,
		Content: "This is a test comment",
	}

	comment, err := repository.CreateComment(user.ID, commentReq)
	if err != nil {
		t.Errorf("Expected no error creating comment, got %v", err)
		return
	}

	if comment == nil {
		t.Error("Expected non-nil comment")
		return
	}

	if comment.UserID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, comment.UserID)
	}

	if comment.PostID != post.ID {
		t.Errorf("Expected post ID %d, got %d", post.ID, comment.PostID)
	}

	if comment.Content != commentReq.Content {
		t.Errorf("Expected content %q, got %q", commentReq.Content, comment.Content)
	}

	if comment.ID <= 0 {
		t.Errorf("Expected positive ID, got %d", comment.ID)
	}
}

func TestCreateCommentEmptyContent(t *testing.T) {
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

	// Test creating a comment with empty content
	commentReq := models.CreateCommentRequest{
		PostID:  post.ID,
		Content: "",
	}

	_, err = repository.CreateComment(user.ID, commentReq)
	if err == nil {
		t.Error("Expected error for empty content, got nil")
	}
}

func TestCreateCommentInvalidPostID(t *testing.T) {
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

	// Test creating a comment with invalid post ID
	commentReq := models.CreateCommentRequest{
		PostID:  0,
		Content: "This is a test comment",
	}

	_, err = repository.CreateComment(user.ID, commentReq)
	if err == nil {
		t.Error("Expected error for invalid post ID, got nil")
	}
}

func TestGetPostComments(t *testing.T) {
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

	// Create comments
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

	// Get post comments
	comments, err := repository.GetPostComments(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting post comments, got %v", err)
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

func TestGetPostCommentsEmpty(t *testing.T) {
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

	// Get post comments (should be empty)
	comments, err := repository.GetPostComments(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting post comments, got %v", err)
		return
	}

	if len(comments) != 0 {
		t.Errorf("Expected 0 comments, got %d", len(comments))
	}
}

func TestGetPostCommentsInvalidPostID(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Try to get comments for invalid post ID
	comments, err := repository.GetPostComments(0)
	if err == nil {
		t.Error("Expected error for invalid post ID, got nil")
	}

	if comments != nil {
		t.Error("Expected nil comments for invalid post ID")
	}
}
