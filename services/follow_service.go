package services

import (
	"fb-clone/models"
	"fb-clone/repository"
	"fmt"
)

func FollowUser(followerID int, req models.FollowRequest) error {
	// Validate input
	if followerID <= 0 {
		return fmt.Errorf("invalid follower ID")
	}

	if req.FollowingID <= 0 {
		return fmt.Errorf("invalid following ID")
	}

	if followerID == req.FollowingID {
		return fmt.Errorf("cannot follow yourself")
	}

	// Create follow relationship
	_, err := repository.FollowUser(followerID, req)
	if err != nil {
		return fmt.Errorf("failed to follow user: %w", err)
	}

	// Create notification for the user being followed
	err = CreateFollowNotification(req.FollowingID, followerID)
	if err != nil {
		// Log error but don't fail the follow operation
		// In a real system, this might be handled differently
		return fmt.Errorf("follow succeeded but failed to create notification: %w", err)
	}

	return nil
}

func UnfollowUser(followerID int, req models.FollowRequest) error {
	// Validate input
	if followerID <= 0 {
		return fmt.Errorf("invalid follower ID")
	}

	if req.FollowingID <= 0 {
		return fmt.Errorf("invalid following ID")
	}

	err := repository.UnfollowUser(followerID, req)
	if err != nil {
		return fmt.Errorf("failed to unfollow user: %w", err)
	}

	return nil
}
