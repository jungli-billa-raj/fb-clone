package models

type FeedResponse struct {
	Posts []PostWithUser `json:"posts"`
}

type PostWithUser struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt string    `json:"created_at"`
	UserName  string    `json:"user_name"`
	UserEmail string    `json:"user_email"`
}
