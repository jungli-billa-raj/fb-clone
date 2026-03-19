package handlers

import (
	"encoding/json"
	"net/http"
	"fb-clone/repository"
)

func FeedHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// For now, we'll use a mock user ID (in a real app, this would come from authentication)
	userID := 1
	
	feed, err := repository.GetUserFeed(userID)
	if err != nil {
		http.Error(w, "Failed to get feed", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(feed)
}
