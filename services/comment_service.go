package services

import (
	"fb-clone/models"
	"fb-clone/repository"
	"fmt"
)

func CreateComment(userID int, req models.CreateCommentRequest) (*models.Comment, error) {
	// Validate input
	if userID <= 0 {
		return nil, fmt.Errorf("invalid user ID")
	}

	if req.PostID <= 0 {
		return nil, fmt.Errorf("invalid post ID")
	}

	if req.Content == "" {
		return nil, fmt.Errorf("content cannot be empty")
	}

	// Check if post exists (this would be a repository call in a real implementation)
	// For now, we'll assume the post exists if we can create a comment
	comment, err := repository.CreateComment(userID, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return comment, nil
}

func GetPostComments(postID int) ([]*models.Comment, error) {
	// Validate input
	if postID <= 0 {
		return nil, fmt.Errorf("invalid post ID")
	}

	comments, err := repository.GetPostComments(postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post comments: %w", err)
	}

	return comments, nil
}
