package domain

import (
	"time"
)

type Post struct {
	ID            int        `json:"id"`
	Title         string     `json:"title"`
	Content       string     `json:"content"`
	ImageURL      *string    `json:"image_url"`
	UserSessionID string     `json:"user_session_id"`
	CreatedAt     time.Time  `json:"created_at"`
	ArchivedAt    *time.Time `json:"archived_at"`
	IsArchived    bool       `json:"is_archived"`
	Comments      []Comment
}
