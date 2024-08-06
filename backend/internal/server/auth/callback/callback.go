package callback

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"ibd-trader/internal/auth"
	"ibd-trader/internal/database"
	"ibd-trader/internal/server/middleware"
)

func Handler(
	logger *slog.Logger,
	userStore database.UserStore,
	sessionStore database.SessionStore,
	auth *auth.Authenticator,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Timeout callback operations after 10 seconds
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		// Check state
		state := r.URL.Query().Get("state")
		if state == "" {
			http.Error(w, "No state provided", http.StatusBadRequest)
			return
		}

		exists, err := sessionStore.CheckState(ctx, state)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to check state", "error", err)
			http.Error(w, "Failed to check state", http.StatusInternalServerError)
			return
		}
		if !exists {
			http.Error(w, "Invalid state", http.StatusBadRequest)
			return
		}

		// Exchange code for token
		token, err := auth.Exchange(ctx, r.URL.Query().Get("code"))
		if err != nil {
			logger.ErrorContext(ctx, "Failed to exchange code", "error", err)
			http.Error(w, "Failed to exchange code", http.StatusUnauthorized)
			return
		}

		// Verify token
		idToken, err := auth.VerifyIDToken(ctx, token)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to verify ID token", "error", err)
			http.Error(w, "Failed to verify ID token", http.StatusInternalServerError)
			return
		}

		// Add user to database
		if err := userStore.AddUser(ctx, idToken.Subject); err != nil {
			logger.ErrorContext(ctx, "Failed to add user", "error", err)
			http.Error(w, "Failed to add user", http.StatusInternalServerError)
			return
		}

		// Create session
		session, err := sessionStore.CreateSession(ctx, token, idToken)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to create session", "error", err)
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		// Set session cookie
		http.SetCookie(w, &http.Cookie{
			Name:       middleware.SessionCookie,
			Value:      session,
			Path:       "/",
			Domain:     "",
			Expires:    token.Expiry,
			RawExpires: "",
			MaxAge:     0,
			Secure:     true,
			HttpOnly:   true,
			SameSite:   http.SameSiteLaxMode,
			Raw:        "",
			Unparsed:   nil,
		})

		// Redirect
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
	}
}
