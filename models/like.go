package models

import "time"

type Like struct {
	UserID    int       `json:"user_id"`
	PostID    int       `json:"post_id"`
	CreatedAt time.Time `json:"created_at"`
}

type LikeRequest struct {
	PostID int `json:"post_id"`
}

type LikeResponse struct {
	UserID    int       `json:"user_id"`
	PostID    int       `json:"post_id"`
	CreatedAt time.Time `json:"created_at"`
}

type LikeCountResponse struct {
	PostID int `json:"post_id"`
	Count  int `json:"count"`
}
