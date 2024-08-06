package creds

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"ibd-trader/internal/database"
)

func Handler(
	logger *slog.Logger,
	db database.UserStore,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b body
		err := json.NewDecoder(r.Body).Decode(&b)
		if err != nil {
			logger.Error("unable to decode request body", "error", err)
			http.Error(w, "unable to decode request body", http.StatusBadRequest)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		// Get session from context
		session, ok := ctx.Value("session").(*database.Session)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Add IBD creds to user
		err = db.AddIBDCreds(ctx, session.Subject, b.Username, b.Password)
		if err != nil {
			logger.ErrorContext(ctx, "unable to add IBD creds", "error", err)
			http.Error(w, "unable to add IBD creds", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}

type body struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
