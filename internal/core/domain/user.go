package domain

import (
	"time"
)

type User struct {
	ID          int       `json:"id"`
	SessionID   string    `json:"session_id"`
	AvatarID    int       `json:"avatar_id"`
	AvatarURL   string    `json:"avatar_url"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type Avatar struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

func NewUser(sessionId string, AvatarID int, AvatarURL string, displayName string, createdAt, expiresAt time.Time) *User {
	return &User{
		SessionID:   sessionId,
		AvatarID:    AvatarID,
		AvatarURL:   AvatarURL,
		DisplayName: displayName,
		CreatedAt:   createdAt,
		ExpiresAt:   expiresAt,
	}
}
