package middleware

import (
	"context"
	"log"
	"net/http"

	"1337b04rd/internal/core/domain"
	"1337b04rd/internal/core/ports"
)

type ContextKey string

const SessionIDKey ContextKey = "sessionID"

func SessionMiddleware(userService ports.UserService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		// Helper function to create and set a session cookie
		setSessionCookie := func(w http.ResponseWriter, user domain.User) {
			sessionCookie := http.Cookie{
				Name:     "user_session",
				Value:    user.SessionID,
				Path:     "/",
				Expires:  user.ExpiresAt,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
				Secure:   false,
			}
			http.SetCookie(w, &sessionCookie)
		}

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("user_session")

			// Case 1: No session cookie, create a new user session
			if err == http.ErrNoCookie {
				ctx := r.Context()
				user, err := userService.CreateUser(ctx)
				if err != nil {
					http.Error(w, "Failed to create user session", http.StatusInternalServerError)
					return
				}

				setSessionCookie(w, user) // Set the session cookie
				ctx = context.WithValue(ctx, SessionIDKey, user.SessionID)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// Case 2: Session cookie exists, validate session
			if err != nil {
				http.Error(w, "Invalid session", http.StatusBadRequest)
				return
			}

			// Validate session from cookie
			ctx := r.Context()
			_, err = userService.GetUser(ctx, cookie.Value)
			if err != nil {
				// If session is invalid, create a new user session
				user, err := userService.CreateUser(ctx)
				if err != nil {
					http.Error(w, "Failed to create user session", http.StatusInternalServerError)
					return
				}

				setSessionCookie(w, user) // Set the session cookie
				ctx = context.WithValue(ctx, SessionIDKey, user.SessionID)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// Case 3: Refresh session if valid
			err = userService.RefreshSession(ctx, cookie.Value)
			if err != nil {
				log.Printf("Failed to refresh session: %v", err)
			}

			// Continue with the valid session in context
			ctx = context.WithValue(ctx, SessionIDKey, cookie.Value)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetSessionID(r *http.Request) (string, bool) {
	sessionID, ok := r.Context().Value(SessionIDKey).(string)
	return sessionID, ok
}
