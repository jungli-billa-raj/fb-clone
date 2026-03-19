package main

import (
	"fb-clone/handlers"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func main() {
	// Routes
	http.HandleFunc("/ping", handlers.PingHandler)
	http.HandleFunc("/signup", handlers.SignupHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			handlers.CreatePostHandler(w, r)
		case "GET":
			handlers.GetPostsHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/follow", handlers.FollowHandler)
	http.HandleFunc("/unfollow", handlers.UnfollowHandler)
	http.HandleFunc("/feed", handlers.FeedHandler)
	http.HandleFunc("/like", handlers.LikeHandler)
	http.HandleFunc("/unlike", handlers.UnlikeHandler)
	http.HandleFunc("/comments", handlers.CreateCommentHandler)
	http.HandleFunc("/notifications", handlers.GetNotificationsHandler)
	http.HandleFunc("/notifications/read", handlers.MarkNotificationAsReadHandler)
	http.HandleFunc("/posts/", func(w http.ResponseWriter, r *http.Request) {
		// Handle /posts/{id}/likes
		if strings.HasSuffix(r.URL.Path, "/likes") {
			handlers.GetPostLikesHandler(w, r)
			return
		}

		// Handle /posts/{id}/comments
		if strings.HasSuffix(r.URL.Path, "/comments") {
			handlers.GetPostCommentsHandler(w, r)
			return
		}

		// Handle existing post routes
		switch r.Method {
		case "POST":
			handlers.CreatePostHandler(w, r)
		case "GET":
			handlers.GetPostsHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
