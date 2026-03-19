package tests

import (
	"fb-clone/models"
	"fb-clone/repository"
	"testing"
)

func TestFollowUser(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create two users
	user1, err := repository.CreateUser(models.CreateUserRequest{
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

	follow, err := repository.FollowUser(user1.ID, followReq)

	if err != nil {
		t.Errorf("Expected no error following user, got %v", err)
		return
	}

	if follow == nil {
		t.Error("Expected non-nil follow")
		return
	}

	if follow.FollowerID != user1.ID {
		t.Errorf("Expected follower ID %d, got %d", user1.ID, follow.FollowerID)
	}

	if follow.FollowingID != user2.ID {
		t.Errorf("Expected following ID %d, got %d", user2.ID, follow.FollowingID)
	}
}

func TestUnfollowUser(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create two users
	user1, err := repository.CreateUser(models.CreateUserRequest{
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

	// User1 follows User2 first
	followReq := models.FollowRequest{
		FollowingID: user2.ID,
	}

	_, err = repository.FollowUser(user1.ID, followReq)
	if err != nil {
		t.Errorf("Expected no error following user, got %v", err)
		return
	}

	// Now unfollow
	err = repository.UnfollowUser(user1.ID, followReq)

	if err != nil {
		t.Errorf("Expected no error unfollowing user, got %v", err)
		return
	}

	// Try to unfollow again (should fail)
	err = repository.UnfollowUser(user1.ID, followReq)

	if err == nil {
		t.Error("Expected error when unfollowing user that is not followed")
		return
	}
}

func TestFollowUserDuplicate(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create two users
	user1, err := repository.CreateUser(models.CreateUserRequest{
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

	_, err = repository.FollowUser(user1.ID, followReq)
	if err != nil {
		t.Errorf("Expected no error following user, got %v", err)
		return
	}

	// Try to follow again (should fail)
	follow, err := repository.FollowUser(user1.ID, followReq)

	if err == nil {
		t.Error("Expected error when trying to follow same user twice")
		return
	}

	if follow != nil {
		t.Error("Expected nil follow when duplicate follow error occurs")
	}
}

func TestFollowUserSelf(t *testing.T) {
	// Reset storage before test
	repository.ResetTestStorage()

	// Create a user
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

	follow, err := repository.FollowUser(user1.ID, followReq)

	if err == nil {
		t.Error("Expected error when trying to follow yourself")
		return
	}

	if follow != nil {
		t.Error("Expected nil follow when self-follow error occurs")
	}
}
