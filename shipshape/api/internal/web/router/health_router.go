package router

import (
	"log/slog"
	"net/http"

	"shipshape/internal/web/dto"
	"shipshape/internal/web/middleware"
	"shipshape/internal/web/utils"
)

// RegisterHealthRoutes exposes process readiness without requiring a session.
// Dependency readiness must be added when external adapters are wired in.
func RegisterHealthRoutes(mux *http.ServeMux, logger *slog.Logger) {
	mux.Handle("GET /healthz", middleware.ErrorHandler(logger, func(w http.ResponseWriter, r *http.Request) error {
		return utils.WriteJSON(w, http.StatusOK, dto.HealthResponse{Status: "ok"})
	}))
}
