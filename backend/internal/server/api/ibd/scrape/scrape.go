package scrape

import (
	"log/slog"
	"net/http"

	"ibd-trader/internal/leader/manager/ibd/scrape"

	"github.com/redis/go-redis/v9"
)

func Handler(
	logger *slog.Logger,
	client *redis.Client,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Publish to the scrape channel to force a scrape.
		err := client.Publish(r.Context(), scrape.Channel, "").Err()
		if err != nil {
			logger.Error("failed to publish to scrape channel", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
	}
}
