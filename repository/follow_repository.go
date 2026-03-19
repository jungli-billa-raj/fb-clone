package repository

import (
	"fb-clone/models"
	"fmt"
	"time"
)

// In-memory storage for follows (will be replaced with real DB later)
var follows = make(map[string]*models.Follow) // key: "followerID:followingID"

func FollowUser(followerID int, req models.FollowRequest) (*models.Follow, error) {
	// Basic validation
	if req.FollowingID <= 0 {
		return nil, fmt.Errorf("invalid following ID")
	}

	if followerID <= 0 {
		return nil, fmt.Errorf("invalid follower ID")
	}

	// Cannot follow yourself
	if followerID == req.FollowingID {
		return nil, fmt.Errorf("cannot follow yourself")
	}

	// Check if already following
	key := fmt.Sprintf("%d:%d", followerID, req.FollowingID)
	if _, exists := follows[key]; exists {
		return nil, fmt.Errorf("already following")
	}

	// Create follow
	follow := &models.Follow{
		FollowerID:  followerID,
		FollowingID: req.FollowingID,
		CreatedAt:   time.Now(),
	}

	// Store follow
	follows[key] = follow

	return follow, nil
}

func UnfollowUser(followerID int, req models.FollowRequest) error {
	// Basic validation
	if req.FollowingID <= 0 {
		return fmt.Errorf("invalid following ID")
	}

	if followerID <= 0 {
		return fmt.Errorf("invalid follower ID")
	}

	// Check if following exists
	key := fmt.Sprintf("%d:%d", followerID, req.FollowingID)
	if _, exists := follows[key]; !exists {
		return fmt.Errorf("not following")
	}

	// Remove follow
	delete(follows, key)

	return nil
}
