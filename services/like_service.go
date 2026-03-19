package services

import (
	"fb-clone/models"
	"fb-clone/repository"
	"fmt"
)

func LikePost(userID int, req models.LikeRequest) (*models.Like, error) {
	// Validate input
	if req.PostID <= 0 {
		return nil, fmt.Errorf("invalid post ID")
	}

	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	// Check if post exists (this would be a repository call in a real implementation)
	// For now, we'll assume the post exists if we can create a like
	like, err := repository.LikePost(userID, req)
	if err != nil {
		return nil, fmt.Errorf("failed to like post: %w", err)
	}

	// Get post to find author and create notification
	post, err := repository.GetPostByID(req.PostID)
	if err == nil && post.UserID != userID {
		// Create notification for post author (only if someone else liked their post)
		err = CreateLikeNotification(post.UserID, req.PostID)
		if err != nil {
			// Log error but don't fail the like operation
			// In a real system, this might be handled differently
			return like, fmt.Errorf("like succeeded but failed to create notification: %w", err)
		}
	}

	return like, nil
}

func UnlikePost(userID, postID int) error {
	// Validate input
	if postID <= 0 {
		return fmt.Errorf("invalid post ID")
	}

	if userID <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	err := repository.UnlikePost(userID, postID)
	if err != nil {
		return fmt.Errorf("failed to unlike post: %w", err)
	}

	return nil
}

func GetPostLikes(postID int) ([]*models.Like, error) {
	// Validate input
	if postID <= 0 {
		return nil, fmt.Errorf("invalid post ID")
	}

	likes, err := repository.GetPostLikes(postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post likes: %w", err)
	}

	return likes, nil
}

func GetLikeCount(postID int) (int, error) {
	// Validate input
	if postID <= 0 {
		return 0, fmt.Errorf("invalid post ID")
	}

	count, err := repository.GetLikeCount(postID)
	if err != nil {
		return 0, fmt.Errorf("failed to get like count: %w", err)
	}

	return count, nil
}
