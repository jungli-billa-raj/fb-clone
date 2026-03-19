package repository

import (
	"fb-clone/models"
	"fmt"
	"time"
)

func GetUserFeed(userID int) (*models.FeedResponse, error) {
	// Get all users that this user follows
	followedUserIDs := make([]int, 0)
	for key := range follows {
		// Parse key "followerID:followingID"
		var followerID, followingID int
		_, err := fmt.Sscanf(key, "%d:%d", &followerID, &followingID)
		if err != nil {
			continue
		}

		if followerID == userID {
			followedUserIDs = append(followedUserIDs, followingID)
		}
	}

	// Get all posts from followed users
	feedPosts := make([]models.PostWithUser, 0)
	for _, post := range posts {
		// Check if post is from a followed user
		isFollowed := false
		for _, followedID := range followedUserIDs {
			if post.UserID == followedID {
				isFollowed = true
				break
			}
		}

		if isFollowed {
			// Get user info
			user, exists := usersByEmail[getUserEmailByID(post.UserID)]
			if !exists {
				continue
			}

			feedPost := models.PostWithUser{
				ID:        post.ID,
				UserID:    post.UserID,
				Content:   post.Content,
				CreatedAt: post.CreatedAt.Format(time.RFC3339),
				UserName:  user.Name,
				UserEmail: user.Email,
			}

			feedPosts = append(feedPosts, feedPost)
		}
	}

	// Sort by latest (newest first), then by ID as tiebreaker
	for i := 0; i < len(feedPosts); i++ {
		for j := 0; j < len(feedPosts)-1-i; j++ {
			time1, err1 := time.Parse(time.RFC3339, feedPosts[j].CreatedAt)
			time2, err2 := time.Parse(time.RFC3339, feedPosts[j+1].CreatedAt)

			shouldSwap := false
			if err1 == nil && err2 == nil {
				if time1.Before(time2) {
					shouldSwap = true
				} else if time1.Equal(time2) && feedPosts[j].ID < feedPosts[j+1].ID {
					// If timestamps are equal, sort by ID (higher ID = newer)
					shouldSwap = true
				}
			}

			if shouldSwap {
				feedPosts[j], feedPosts[j+1] = feedPosts[j+1], feedPosts[j]
			}
		}
	}

	return &models.FeedResponse{
		Posts: feedPosts,
	}, nil
}

// Helper function to get user email by ID (for testing)
func getUserEmailByID(userID int) string {
	for email, user := range usersByEmail {
		if user.ID == userID {
			return email
		}
	}
	return ""
}
