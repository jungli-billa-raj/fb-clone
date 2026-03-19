package handlers

import (
	"encoding/json"
	"fb-clone/models"
	"fb-clone/services"
	"net/http"
	"strconv"
	"strings"
)

func LikeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.LikeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Basic validation
	if req.PostID <= 0 {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// For now, we'll use a mock user ID (in a real app, this would come from authentication)
	// We'll parse it from header for testing purposes
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		// Default to user ID 1 for backward compatibility
		userIDStr = "1"
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil || userID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	like, err := services.LikePost(userID, req)
	if err != nil {
		if err.Error() == "user already liked this post" {
			http.Error(w, "Already liked", http.StatusConflict)
			return
		}
		http.Error(w, "Failed to like post", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(like)
}

func UnlikeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.LikeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Basic validation
	if req.PostID <= 0 {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// For now, we'll use a mock user ID (in a real app, this would come from authentication)
	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		// Default to user ID 1 for backward compatibility
		userIDStr = "1"
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil || userID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	err = services.UnlikePost(userID, req.PostID)
	if err != nil {
		if err.Error() == "like not found" {
			http.Error(w, "Like not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to unlike post", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Post unliked successfully"})
}

func GetPostLikesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract post ID from URL path
	// URL format: /posts/{postID}/likes
	path := strings.TrimPrefix(r.URL.Path, "/posts/")
	pathParts := strings.Split(path, "/")
	
	if len(pathParts) < 2 || pathParts[1] != "likes" {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	postID, err := strconv.Atoi(pathParts[0])
	if err != nil || postID <= 0 {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	likes, err := services.GetPostLikes(postID)
	if err != nil {
		http.Error(w, "Failed to get post likes", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(likes)
}
