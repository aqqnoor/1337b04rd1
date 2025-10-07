package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
)

const (
	rickAndMortyAPIBaseURL = "https://rickandmortyapi.com/api"
	sessionDuration        = 7 * 24 * time.Hour // 1 week
)

type RickAndMortyCharacter struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Image   string `json:"image"`
	Status  string `json:"status"`
	Species string `json:"species"`
}

type RickAndMortyResponse struct {
	Info struct {
		Count int `json:"count"`
	} `json:"info"`
	Results []RickAndMortyCharacter `json:"results"`
}

type UserService struct {
	userRepo     ports.UserRepo
	httpClient   *http.Client
	logger       *slog.Logger
	totalAvatars int
}

func NewUserService(userRepo ports.UserRepo, logger *slog.Logger) *UserService {
	return &UserService{
		userRepo:   userRepo,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		logger:     logger,
	}
}

func (s *UserService) CreateUser(ctx context.Context) (domain.User, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to generate session ID: %w", err)
	}

	avatar, err := s.GetRickAndMortyAvatar(ctx)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to get avatar: %w", err)
	}

	now := time.Now()
	expiresAt := now.Add(sessionDuration)

	displayName := avatar.Name

	user := domain.NewUser(
		sessionID,
		avatar.ID,
		avatar.URL,
		displayName,
		now,
		expiresAt,
	)

	createdUser, err := s.userRepo.Create(ctx, *user)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to store user: %w", err)
	}

	return createdUser, nil
}

func (s *UserService) GetUser(ctx context.Context, sessionID string) (domain.User, error) {
	user, err := s.userRepo.GetBySessionID(ctx, sessionID)
	if err != nil {
		log.Printf("GetUser: sessionID not found: %s", sessionID)
		return domain.User{}, err
	}

	if user.ExpiresAt.Before(time.Now()) {
		log.Printf("GetUser: session expired")
		return domain.User{}, errors.New("session expired")
	}

	return user, nil
}

func (s *UserService) UpdateCustomName(ctx context.Context, sessionID string, customName string) error {
	user, err := s.GetUser(ctx, sessionID)
	if err != nil {
		return err
	}

	user.DisplayName = customName

	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *UserService) RefreshSession(ctx context.Context, sessionID string) error {
	user, err := s.GetUser(ctx, sessionID)
	if err != nil {
		return err
	}

	user.ExpiresAt = time.Now().Add(sessionDuration)

	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (s *UserService) GetUserAvatarForPost(ctx context.Context, sessionID string, postID string) (domain.User, error) {
	user, err := s.GetUser(ctx, sessionID)
	if err != nil {
		return domain.User{}, err
	}

	usersInPost, err := s.userRepo.GetUsersByPostID(ctx, postID)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to get users in post: %w", err)
	}

	for _, u := range usersInPost {
		if u.SessionID == sessionID {
			return user, nil
		}
	}

	usedAvatars := make(map[int]bool)
	for _, u := range usersInPost {
		usedAvatars[u.AvatarID] = true
	}

	if !usedAvatars[user.AvatarID] {
		return user, nil
	}

	totalAvatars, err := s.getTotalAvatarCount(ctx)
	if err != nil {
		s.logger.Error("Failed to get total avatar count, using default", "error", err)
		totalAvatars = 82
	}

	if len(usedAvatars) >= totalAvatars {
		avatarUsage, err := s.userRepo.GetAvatarUsage(ctx)
		if err != nil {
			return domain.User{}, fmt.Errorf("failed to get avatar usage: %w", err)
		}

		var leastUsedID int
		minUsage := -1
		for id, usage := range avatarUsage {
			if minUsage == -1 || usage < minUsage {
				minUsage = usage
				leastUsedID = id
			}
		}

		avatar, err := s.getSpecificRickAndMortyAvatar(ctx, leastUsedID)
		if err != nil {
			return domain.User{}, fmt.Errorf("failed to get specific avatar: %w", err)
		}

		user.AvatarID = avatar.ID
		user.AvatarURL = avatar.URL
		user.DisplayName = avatar.Name

		if err := s.userRepo.Update(ctx, user); err != nil {
			return domain.User{}, fmt.Errorf("failed to update user avatar: %w", err)
		}

		return user, nil
	}

	var unusedID int
	for i := 1; i <= totalAvatars; i++ {
		if !usedAvatars[i] {
			unusedID = i
			break
		}
	}

	avatar, err := s.getSpecificRickAndMortyAvatar(ctx, unusedID)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to get specific avatar: %w", err)
	}

	user.AvatarID = avatar.ID
	user.AvatarURL = avatar.URL
	user.DisplayName = avatar.Name

	if err := s.userRepo.Update(ctx, user); err != nil {
		return domain.User{}, fmt.Errorf("failed to update user avatar: %w", err)
	}

	return user, nil
}

func (s *UserService) GetRickAndMortyAvatar(ctx context.Context) (domain.Avatar, error) {
	totalAvatars, err := s.getTotalAvatarCount(ctx)
	if err != nil {
		return domain.Avatar{}, err
	}

	randomID := (time.Now().Nanosecond() % totalAvatars) + 1

	return s.getSpecificRickAndMortyAvatar(ctx, randomID)
}

func (s *UserService) getSpecificRickAndMortyAvatar(ctx context.Context, id int) (domain.Avatar, error) {
	url := fmt.Sprintf("%s/character/%d", rickAndMortyAPIBaseURL, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return domain.Avatar{}, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return domain.Avatar{}, fmt.Errorf("failed to fetch avatar: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Avatar{}, fmt.Errorf("API returned non-200 status: %d", resp.StatusCode)
	}

	var character RickAndMortyCharacter
	if err := json.NewDecoder(resp.Body).Decode(&character); err != nil {
		return domain.Avatar{}, fmt.Errorf("failed to decode API response: %w", err)
	}

	return domain.Avatar{
		ID:   character.ID,
		Name: character.Name,
		URL:  character.Image,
	}, nil
}

func (s *UserService) getTotalAvatarCount(ctx context.Context) (int, error) {
	if s.totalAvatars > 0 {
		return s.totalAvatars, nil
	}

	url := fmt.Sprintf("%s/character", rickAndMortyAPIBaseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch character count: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned non-200 status: %d", resp.StatusCode)
	}

	var apiResp RickAndMortyResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return 0, fmt.Errorf("failed to decode API response: %w", err)
	}

	s.totalAvatars = apiResp.Info.Count
	return s.totalAvatars, nil
}

func generateSessionID() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
