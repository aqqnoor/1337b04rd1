package handlers

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"

	"1337b04rd/internal/adapters/middleware"
	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
)

type PostHandler struct {
	postService ports.PostService
	storage     ports.ImageStorage
}

func NewPostHandler(postService ports.PostService, storage ports.ImageStorage) *PostHandler {
	return &PostHandler{
		postService: postService,
		storage:     storage,
	}
}

func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionID, ok := middleware.GetSessionID(r)
	if !ok {
		http.Error(w, "no active session, please refrresh the page", http.StatusNotFound)
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("subject")
	content := r.FormValue("comment")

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
			log.Println("Error reading image:", err)
			return
		}

		filename := generateRandomFilename(header.Filename)

		uploadedURL, err := h.storage.UploadPost(ctx, filename, buf.Bytes(), contentType)
		if err != nil {
			http.Error(w, "failed to upload image", http.StatusInternalServerError)
			log.Println("Error uploading image:", err)
			return
		}

		imageURL = &uploadedURL

		log.Println("Uploaded image to:", uploadedURL)
	}

	newPost := domain.Post{
		Title:         title,
		Content:       content,
		ImageURL:      imageURL,
		UserSessionID: sessionID,
	}

	newPost, err = h.postService.Create(ctx, newPost)
	if err != nil {
		http.Error(w, "failed to create post", http.StatusInternalServerError)
	}

	log.Printf("New post created with ID: %d", newPost.ID)

	http.Redirect(w, r, fmt.Sprintf("/post/%d", newPost.ID), http.StatusSeeOther)
}

func generateRandomFilename(originalName string) string {
	b := make([]byte, 8)
	rand.Read(b)
	ext := filepath.Ext(originalName)
	return hex.EncodeToString(b) + ext
}
