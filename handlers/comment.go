package handlers

import (
	"encoding/json"
	"fb-clone/models"
	"fb-clone/services"
	"net/http"
	"strconv"
	"strings"
)

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateCommentRequest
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

	if req.Content == "" {
		http.Error(w, "Content is required", http.StatusBadRequest)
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

	comment, err := services.CreateComment(userID, req)
	if err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(comment)
}

func GetPostCommentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract post ID from URL path
	// URL format: /posts/{postID}/comments
	path := strings.TrimPrefix(r.URL.Path, "/posts/")
	pathParts := strings.Split(path, "/")
	
	if len(pathParts) < 2 || pathParts[1] != "comments" {
		http.Error(w, "Invalid URL format", http.StatusBadRequest)
		return
	}

	postID, err := strconv.Atoi(pathParts[0])
	if err != nil || postID <= 0 {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	comments, err := services.GetPostComments(postID)
	if err != nil {
		http.Error(w, "Failed to get post comments", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(comments)
}
