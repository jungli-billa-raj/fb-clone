package repository

import (
	"fb-clone/models"
	"fmt"
	"time"
)

// In-memory storage for posts (will be replaced with real DB later)
var posts = make(map[int]*models.Post)
var nextPostID = 1

func CreatePost(userID int, req models.CreatePostRequest) (*models.Post, error) {
	// Basic validation
	if req.Content == "" {
		return nil, fmt.Errorf("content cannot be empty")
	}

	// Create post
	post := &models.Post{
		ID:        nextPostID,
		UserID:    userID,
		Content:   req.Content,
		CreatedAt: time.Now(),
	}

	// Store post
	posts[nextPostID] = post
	nextPostID++

	return post, nil
}

func GetPosts() ([]models.Post, error) {
	// Convert map to slice
	postList := make([]models.Post, 0, len(posts))
	for _, post := range posts {
		postList = append(postList, *post)
	}

	// Sort by latest (newest first)
	// Simple bubble sort for testing (will be replaced with proper DB ordering)
	for i := 0; i < len(postList); i++ {
		for j := 0; j < len(postList)-1-i; j++ {
			if postList[j].CreatedAt.Before(postList[j+1].CreatedAt) {
				postList[j], postList[j+1] = postList[j+1], postList[j]
			}
		}
	}

	return postList, nil
}

func GetPostByID(postID int) (*models.Post, error) {
	// Validate input
	if postID <= 0 {
		return nil, fmt.Errorf("invalid post ID")
	}

	post, exists := posts[postID]
	if !exists {
		return nil, fmt.Errorf("post not found")
	}

	return post, nil
}
