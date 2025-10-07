package domain

import (
	"time"
)

type Comment struct {
	ID              int       `json:"id"`
	PostID          int       `json:"post_id"`
	ParentCommentID *int      `json:"parent_comment_id"`
	UserSessionID   string    `json:"user_session_id"`
	Content         string    `json:"content"`
	ImageURL        *string   `json:"image_url"`
	CreatedAt       time.Time `json:"created_at"`
	DisplayName     string    `json:"display_name"`
	AvatarURL       string    `json:"avatar_url"`
}
