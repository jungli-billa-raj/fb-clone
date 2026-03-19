package tests

import (
	"fb-clone/models"
	"fb-clone/repository"
	"fb-clone/services"
	"testing"
)

func TestLikePostService(t *testing.T) {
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

	// Test liking a post through service
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	like, err := services.LikePost(user.ID, likeReq)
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

func TestLikePostServiceValidation(t *testing.T) {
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

	// Test with invalid post ID (0)
	likeReq := models.LikeRequest{
		PostID: 0,
	}

	_, err = services.LikePost(user.ID, likeReq)
	if err == nil {
		t.Error("Expected error for invalid post ID, got nil")
	}

	// Test with negative post ID
	likeReq.PostID = -1

	_, err = services.LikePost(user.ID, likeReq)
	if err == nil {
		t.Error("Expected error for negative post ID, got nil")
	}
}

func TestUnlikePostService(t *testing.T) {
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

	// Like the post first through service
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	_, err = services.LikePost(user.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post: %v", err)
	}

	// Unlike the post through service
	err = services.UnlikePost(user.ID, post.ID)
	if err != nil {
		t.Errorf("Expected no error unliking post, got %v", err)
		return
	}

	// Verify like is removed by checking count
	count, err := services.GetLikeCount(post.ID)
	if err != nil {
		t.Fatalf("Failed to get like count: %v", err)
	}

	if count != 0 {
		t.Errorf("Expected 0 likes after unlike, got %d", count)
	}
}

func TestGetPostLikesService(t *testing.T) {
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

	// Like the post with both users through service
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	_, err = services.LikePost(user1.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post with user1: %v", err)
	}

	_, err = services.LikePost(user2.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post with user2: %v", err)
	}

	// Get post likes through service
	likes, err := services.GetPostLikes(post.ID)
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

func TestGetLikeCountService(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user
	userReq := models.CreateUserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	user, err := repository.CreateUser(userReq)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Create a post
	postReq := models.CreatePostRequest{
		Content: "Test post content",
	}
	post, err := repository.CreatePost(user.ID, postReq)
	if err != nil {
		t.Fatalf("Failed to create post: %v", err)
	}

	// Check initial like count through service (should be 0)
	count, err := services.GetLikeCount(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting like count, got %v", err)
		return
	}

	if count != 0 {
		t.Errorf("Expected initial like count to be 0, got %d", count)
	}

	// Like the post through service
	likeReq := models.LikeRequest{
		PostID: post.ID,
	}

	_, err = services.LikePost(user.ID, likeReq)
	if err != nil {
		t.Fatalf("Failed to like post: %v", err)
	}

	// Check like count through service (should be 1)
	count, err = services.GetLikeCount(post.ID)
	if err != nil {
		t.Errorf("Expected no error getting like count, got %v", err)
		return
	}

	if count != 1 {
		t.Errorf("Expected like count to be 1, got %d", count)
	}
}
