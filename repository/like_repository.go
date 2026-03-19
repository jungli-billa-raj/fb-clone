package repository

import (
	"fb-clone/models"
	"fmt"
	"time"
)

// In-memory storage for likes (will be replaced with real DB later)
var likes = make(map[string]*models.Like)

func LikePost(userID int, req models.LikeRequest) (*models.Like, error) {
	// Create a unique key for user-post combination
	key := fmt.Sprintf("%d-%d", userID, req.PostID)
	
	// Check if user already liked this post
	if _, exists := likes[key]; exists {
		return nil, fmt.Errorf("user already liked this post")
	}

	// Create the like
	like := &models.Like{
		UserID:    userID,
		PostID:    req.PostID,
		CreatedAt: time.Now(),
	}

	// Store the like
	likes[key] = like

	return like, nil
}

func UnlikePost(userID, postID int) error {
	// Create a unique key for user-post combination
	key := fmt.Sprintf("%d-%d", userID, postID)
	
	// Check if like exists
	if _, exists := likes[key]; !exists {
		return fmt.Errorf("like not found")
	}

	// Remove the like
	delete(likes, key)

	return nil
}

func GetPostLikes(postID int) ([]*models.Like, error) {
	var postLikes []*models.Like

	// Iterate through all likes and find ones for this post
	for _, like := range likes {
		if like.PostID == postID {
			postLikes = append(postLikes, like)
		}
	}

	return postLikes, nil
}

func GetLikeCount(postID int) (int, error) {
	count := 0

	// Count likes for this post
	for _, like := range likes {
		if like.PostID == postID {
			count++
		}
	}

	return count, nil
}
