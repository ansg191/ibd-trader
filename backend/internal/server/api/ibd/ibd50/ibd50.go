package ibd50

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"ibd-trader/internal/ibd"
)

func Handler(
	logger *slog.Logger,
	client *ibd.Client,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := client.GetIBD50(r.Context())
		if err != nil {
			logger.Error("unable to get IBD50", "error", err)
			http.Error(w, "unable to get IBD50", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(list)
	}
}
