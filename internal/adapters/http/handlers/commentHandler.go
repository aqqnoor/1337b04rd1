package handlers

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"1337b04rd/internal/adapters/middleware"
	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
)

type CommentHandler struct {
	commentService ports.CommentService
	userService    ports.UserService
	storage        ports.ImageStorage
}

func NewCommentHandler(commentService ports.CommentService, userService ports.UserService, storage ports.ImageStorage) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
		userService:    userService,
		storage:        storage,
	}
}

func (h *CommentHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionID, ok := middleware.GetSessionID(r)
	if !ok {
		http.Error(w, "session not found", http.StatusUnauthorized)
		return
	}

	user, err := h.userService.GetUser(ctx, sessionID)
	if err != nil {
		http.Error(w, "failed to fetch user info", http.StatusInternalServerError)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}

	postIDStr := r.FormValue("post_id")
	content := r.FormValue("comment")
	parentIDStr := r.FormValue("parent_id")

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	var parentID *int
	if parentIDStr != "" {
		if pid, err := strconv.Atoi(parentIDStr); err == nil {
			parentID = &pid
		}
	}

	var imageURL *string
	file, header, err := r.FormFile("file")
	if err == nil {
		defer file.Close()

		contentType := header.Header.Get("Content-Type")
		if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/gif" {
			http.Error(w, "unsupported image type", http.StatusBadRequest)
			return
		}

		buf := new(bytes.Buffer)
		if _, err := io.Copy(buf, file); err != nil {
			http.Error(w, "failed to read image", http.StatusInternalServerError)
			return
		}

		filename := generateRandomFilename(header.Filename)
		uploadedURL, err := h.storage.UploadComment(ctx, filename, buf.Bytes(), contentType)
		if err != nil {
			http.Error(w, "failed to upload image", http.StatusInternalServerError)
			return
		}
		imageURL = &uploadedURL

		log.Println("Uploaded image to:", uploadedURL)
	}

	newComment := domain.Comment{
		PostID:          postID,
		ParentCommentID: parentID,
		UserSessionID:   sessionID,
		Content:         content,
		ImageURL:        imageURL,
		CreatedAt:       time.Now(),
		DisplayName:     user.DisplayName,
		AvatarURL:       user.AvatarURL,
	}

	savedComment, err := h.commentService.CreateComment(ctx, newComment)
	if err != nil {
		http.Error(w, "failed to create comment", http.StatusInternalServerError)
		return
	}

	log.Printf("Comment %d added to post %d", savedComment.ID, savedComment.PostID)
	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}
