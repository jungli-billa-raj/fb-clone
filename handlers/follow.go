package handlers

import (
	"encoding/json"
	"net/http"
	"fb-clone/models"
	"fb-clone/repository"
)

func FollowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var req models.FollowRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	// Basic validation
	if req.FollowingID <= 0 {
		http.Error(w, "Valid following_id is required", http.StatusBadRequest)
		return
	}
	
	// For now, we'll use a mock user ID (in a real app, this would come from authentication)
	followerID := 1
	
	follow, err := repository.FollowUser(followerID, req)
	if err != nil {
		if err.Error() == "already following" {
			http.Error(w, "Already following this user", http.StatusConflict)
		} else if err.Error() == "cannot follow yourself" {
			http.Error(w, "Cannot follow yourself", http.StatusBadRequest)
		} else {
			http.Error(w, "Failed to follow user", http.StatusInternalServerError)
		}
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(follow)
}

func UnfollowHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var req models.FollowRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	// Basic validation
	if req.FollowingID <= 0 {
		http.Error(w, "Valid following_id is required", http.StatusBadRequest)
		return
	}
	
	// For now, we'll use a mock user ID (in a real app, this would come from authentication)
	followerID := 1
	
	err = repository.UnfollowUser(followerID, req)
	if err != nil {
		if err.Error() == "not following" {
			http.Error(w, "Not following this user", http.StatusBadRequest)
		} else {
			http.Error(w, "Failed to unfollow user", http.StatusInternalServerError)
		}
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}
