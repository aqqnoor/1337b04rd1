package config

import (
	"net/http"

	"1337b04rd/internal/adapters/http/handlers"
	"1337b04rd/internal/adapters/middleware"
	"1337b04rd/internal/core/ports"
)

func SetupRoutes(mux *http.ServeMux, pageHandler *handlers.PageHandler, postHandler *handlers.PostHandler, commentHandler *handlers.CommentHandler, userService ports.UserService) {
	sessionMiddleware := middleware.SessionMiddleware(userService)

	// HTML pages
	mux.Handle("/", sessionMiddleware(http.HandlerFunc(pageHandler.ShowCatalog)))
	mux.Handle("/archive", sessionMiddleware(http.HandlerFunc(pageHandler.ShowArchive)))
	mux.Handle("/post/", sessionMiddleware(http.HandlerFunc(pageHandler.ShowPost)))
	mux.Handle("/archive-post/", sessionMiddleware(http.HandlerFunc(pageHandler.ShowArchivePost)))
	mux.Handle("/create", sessionMiddleware(http.HandlerFunc(pageHandler.ShowCreatePostPage)))
	mux.Handle("/settings", sessionMiddleware(http.HandlerFunc(pageHandler.ShowSettingsPage)))

	// API endpoints
	mux.Handle("/api/post/create", sessionMiddleware(http.HandlerFunc(postHandler.Create)))
	mux.Handle("/api/comment/create", sessionMiddleware(http.HandlerFunc(commentHandler.AddComment)))
	mux.Handle("/api/settings/update", sessionMiddleware(http.HandlerFunc(pageHandler.UpdateSettings)))

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("internal/adapters/http/templates/static"))))
}
