package login

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"ibd-trader/internal/auth"
	"ibd-trader/internal/database"
)

func Handler(logger *slog.Logger, store database.SessionStore, auth *auth.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Save state in session table w/o user id
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		state, err := store.CreateState(ctx)
		if err != nil {
			logger.ErrorContext(ctx, "Failed to create state", "error", err)
			http.Error(w, "Failed to create state", http.StatusInternalServerError)
			return
		}

		// Redirect to oauth provider
		http.Redirect(w, r, auth.AuthCodeURL(state), http.StatusTemporaryRedirect)
	}
}
