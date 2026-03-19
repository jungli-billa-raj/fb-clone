package tests

import (
	"fb-clone/models"
	"fb-clone/repository"
	"testing"
)

func TestLikePost(t *testing.T) {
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

	// Test liking a post
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	like, err := repository.LikePost(user.ID, likeReq)
	if err != nil {
		t.Errorf("Expected no error liking post, got %v", err)
		return
	}

	if like == nil {
		t.Error("Expected non-nil like")
		return
	}

	if like.UserID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, like.UserID)
	}

	if like.PostID != post.ID {
		t.Errorf("Expected post ID %d, got %d", post.ID, like.PostID)
	}
}

func TestLikePostTwice(t *testing.T) {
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

	// Like the post first time
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	_, err = repository.LikePost(user.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post first time: %v", err)
	}

	// Try to like the same post again
	_, err = repository.LikePost(user.ID, likeReq)
	if err == nil {
		t.Error("Expected error when liking post twice, got nil")
	}
}

func TestUnlikePost(t *testing.T) {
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

	// Like the post first
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	_, err = repository.LikePost(user.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post: %v", err)
	}

	// Unlike the post
	err = repository.UnlikePost(user.ID, post.ID)
	if err != nil {
		t.Errorf("Expected no error unliking post, got %v", err)
		return
	}

	// Verify like is removed
	likes, err := repository.GetPostLikes(post.ID)
	if err != nil {
		t.Fatalf("Failed to get post likes: %v", err)
	}

	if len(likes) != 0 {
		t.Errorf("Expected 0 likes after unlike, got %d", len(likes))
	}
}

func TestGetPostLikes(t *testing.T) {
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

	// Like the post with both users
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	_, err = repository.LikePost(user1.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post with user1: %v", err)
	}

	_, err = repository.LikePost(user2.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post with user2: %v", err)
	}

	// Get post likes
	likes, err := repository.GetPostLikes(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting post likes, got %v", err)
		return
	}

	if len(likes) != 2 {
		t.Errorf("Expected 2 likes, got %d", len(likes))
	}

	// Verify both users are in the likes
	userIDs := make(map[int]bool)
	for _, like := range likes {
		userIDs[like.UserID] = true
	}

	if !userIDs[user1.ID] {
		t.Error("Expected user1 to be in likes")
	}

	if !userIDs[user2.ID] {
		t.Error("Expected user2 to be in likes")
	}
}

func TestGetLikeCount(t *testing.T) {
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

	// Check initial like count (should be 0)
	count, err := repository.GetLikeCount(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting like count, got %v", err)
		return
	}

	if count != 0 {
		t.Errorf("Expected initial like count to be 0, got %d", count)
	}

	// Like the post with user1
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	_, err = repository.LikePost(user1.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post with user1: %v", err)
	}

	// Check like count (should be 1)
	count, err = repository.GetLikeCount(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting like count, got %v", err)
		return
	}

	if count != 1 {
		t.Errorf("Expected like count to be 1, got %d", count)
	}

	// Like the post with user2
	_, err = repository.LikePost(user2.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post with user2: %v", err)
	}

	// Check like count (should be 2)
	count, err = repository.GetLikeCount(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting like count, got %v", err)
		return
	}

	if count != 2 {
		t.Errorf("Expected like count to be 2, got %d", count)
	}
}
