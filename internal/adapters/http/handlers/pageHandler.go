package handlers

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"1337b04rd/internal/adapters/middleware"
	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
	"1337b04rd/internal/core/services"
)

type PageHandler struct {
	userService    ports.UserService
	postService    ports.PostService
	commentService ports.CommentService
	templates      map[string]*template.Template
}

func NewPageHandler(userService ports.UserService, postService ports.PostService, commentService ports.CommentService) *PageHandler {
	pages := []string{
		"catalog.html",
		"archive.html",
		"post.html",
		"archive-post.html",
		"error.html",
		"create-post.html",
		"settings.html",
	}

	templates := make(map[string]*template.Template)
	for _, page := range pages {
		templatePath := filepath.Join("internal", "adapters", "http", "templates", page)
		templates[page] = template.Must(template.ParseFiles(templatePath))
	}

	return &PageHandler{
		userService:    userService,
		postService:    postService,
		commentService: commentService,
		templates:      templates,
	}
}

func (h *PageHandler) render(w http.ResponseWriter, tmpl string, data interface{}) {
	t, ok := h.templates[tmpl]
	if !ok {
		h.render(w, "error.html", domain.Error{Message: "Template not found"})
		return
	}

	if err := t.Execute(w, data); err != nil {
		log.Printf("template execution error (%s): %v", tmpl, err)
		h.render(w, "error.html", domain.Error{Message: "An error occurred while rendering the page"})
		return
	}
}

func (h *PageHandler) ShowCatalog(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posts, err := h.postService.GetActive(ctx)
	if err != nil {
		log.Printf("failed to get active posts: %v", err)
		h.render(w, "error.html", domain.Error{Message: "Failed to load active posts"})
		return
	}

	h.render(w, "catalog.html", posts)
}

func (h *PageHandler) ShowArchive(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	posts, err := h.postService.GetArchived(ctx)
	if err != nil {
		log.Printf("failed to get archive posts: %v", err)
		h.render(w, "error.html", domain.Error{Message: "Failed to load archive posts"})
		return
	}

	h.render(w, "archive.html", posts)
}

func (h *PageHandler) ShowPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	path := strings.TrimPrefix(r.URL.Path, "/post/")
	if path == "" || strings.Contains(path, "/") {
		log.Printf("invalid post path: %s", r.URL.Path)
		h.render(w, "error.html", domain.Error{Message: "Invalid post ID"})
		return
	}

	postID, err := strconv.Atoi(path)
	if err != nil {
		h.render(w, "error.html", domain.Error{Message: "Invalid post ID"})
		return
	}

	post, err := h.postService.GetPostByID(ctx, postID)
	if err != nil {
		log.Printf("failed to fetch post with ID %d: %v", postID, err)
		h.render(w, "error.html", domain.Error{Message: "Post not found"})
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, postID)
	if err != nil {
		h.render(w, "error.html", domain.Error{Message: "Internal server error"})
		return
	}

	sessionID, ok := middleware.GetSessionID(r)
	if !ok {
		log.Printf("missing session for request to %s", r.URL.Path)
		h.render(w, "error.html", domain.Error{Message: "Session not found"})
		return
	}

	user, err := h.userService.GetUser(ctx, sessionID)
	if err != nil {
		h.render(w, "error.html", domain.Error{Message: "User not found"})
		return
	}
	commentThreads := services.BuildCommentTree(comments)

	data := struct {
		domain.Post
		User     domain.User
		Comments []*services.CommentThread
	}{
		Post:     post,
		User:     user,
		Comments: commentThreads,
	}
	h.render(w, "post.html", data)
}

func (h *PageHandler) ShowArchivePost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	path := strings.TrimPrefix(r.URL.Path, "/archive-post/")
	if path == "" || strings.Contains(path, "/") {
		h.render(w, "error.html", domain.Error{Message: "post not found"})
		return
	}

	postID, err := strconv.Atoi(path)
	if err != nil {
		h.render(w, "error.html", domain.Error{Message: "Internal server error"})
		return
	}

	post, err := h.postService.GetPostByID(ctx, postID)
	if err != nil {
		log.Printf("failed to fetch post with ID %d: %v", postID, err)
		h.render(w, "error.html", domain.Error{Message: "Post not found"})
		return
	}

	comments, err := h.commentService.GetCommentsByPostID(ctx, postID)
	if err != nil {
		h.render(w, "error.html", domain.Error{Message: "Internal server error"})
		return
	}

	sessionID, ok := middleware.GetSessionID(r)
	if !ok {
		log.Printf("missing session for request to %s", r.URL.Path)
		h.render(w, "error.html", domain.Error{Message: "Session not found"})
		return
	}

	user, err := h.userService.GetUser(ctx, sessionID)
	if err != nil {
		h.render(w, "error.html", domain.Error{Message: "User not found"})
		return
	}

	commentThreads := services.BuildCommentTree(comments)

	data := struct {
		domain.Post
		User     domain.User
		Comments []*services.CommentThread
	}{
		Post:     post,
		User:     user,
		Comments: commentThreads,
	}
	h.render(w, "archive-post.html", data)
}

func (h *PageHandler) ShowCreatePostPage(w http.ResponseWriter, r *http.Request) {
	h.render(w, "create-post.html", nil)
}

func (h *PageHandler) ShowSettingsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionID, ok := middleware.GetSessionID(r)
	if !ok {
		log.Printf("missing session for request to %s", r.URL.Path)
		h.render(w, "error.html", domain.Error{Message: "Session not found"})
		return
	}

	user, err := h.userService.GetUser(ctx, sessionID)
	if err != nil {
		h.render(w, "error.html", domain.Error{Message: "User not found"})
		return
	}

	success := r.URL.Query().Get("success")

	h.render(w, "settings.html", map[string]string{
		"Username": user.DisplayName,
		"Success":  success,
	})
}

func (h *PageHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionID, ok := middleware.GetSessionID(r)
	if !ok {
		log.Printf("missing session for request to %s", r.URL.Path)
		h.render(w, "error.html", domain.Error{Message: "Session not found"})
		return
	}

	if err := r.ParseForm(); err != nil {
		log.Printf("form parsing failed: %v", err)
		h.render(w, "error.html", domain.Error{Message: "Invalid form submission"})
		return
	}

	customName := r.FormValue("username")
	if err := h.userService.UpdateCustomName(ctx, sessionID, customName); err != nil {
		log.Printf("error updating user settings: %v", err)
		h.render(w, "error.html", domain.Error{Message: "Failed to update settings"})
		return
	}

	http.Redirect(w, r, "/settings?success=true", http.StatusSeeOther)
}
