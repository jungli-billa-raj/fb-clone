package repository

import (
	"fb-clone/models"
	"fmt"
	"sort"
	"time"
)

// In-memory storage for comments (will be replaced with real DB later)
var comments = make(map[int]*models.Comment)
var nextCommentID = 1

func CreateComment(userID int, req models.CreateCommentRequest) (*models.Comment, error) {
	// Validate input
	if req.PostID <= 0 {
		return nil, fmt.Errorf("invalid post ID")
	}

	if req.Content == "" {
		return nil, fmt.Errorf("content cannot be empty")
	}

	// Create the comment
	comment := &models.Comment{
		ID:        nextCommentID,
		UserID:    userID,
		PostID:    req.PostID,
		Content:   req.Content,
		CreatedAt: time.Now(),
	}

	// Store the comment
	comments[nextCommentID] = comment
	nextCommentID++

	return comment, nil
}

func GetPostComments(postID int) ([]*models.Comment, error) {
	// Validate input
	if postID <= 0 {
		return nil, fmt.Errorf("invalid post ID")
	}

	var postComments []*models.Comment

	// Iterate through all comments and find ones for this post
	for _, comment := range comments {
		if comment.PostID == postID {
			postComments = append(postComments, comment)
		}
	}

	// Sort comments by CreatedAt (oldest first)
	sort.Slice(postComments, func(i, j int) bool {
		return postComments[i].CreatedAt.Before(postComments[j].CreatedAt)
	})

	return postComments, nil
}
