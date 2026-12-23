package httpapi

import (
	"context"
	"errors"
	"net/http"

	"backend/internal/domain"
)

// handleLiveness indica que el proceso esta vivo. No toca la base de datos,
// por lo que responde 200 incluso sin PostgreSQL configurado.
//
// GET /health
func (s *Server) handleLiveness(w http.ResponseWriter, r *http.Request) {
	writeData(w, http.StatusOK, healthResponse{Status: "ok", Database: "not_checked"})
}

// handleReadiness comprueba la conectividad real con la base de datos.
// Devuelve 503 mientras la base de datos no este disponible, con una pista
// sobre que falta por hacer.
//
// GET /health/ready
func (s *Server) handleReadiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.pingTimeout)
	defer cancel()

	err := s.health.Ping(ctx)
	switch {
	case err == nil:
		writeData(w, http.StatusOK, healthResponse{Status: "ok", Database: "up"})
	case errors.Is(err, domain.ErrStorageUnavailable):
		writeJSON(w, http.StatusServiceUnavailable, envelope{Data: healthResponse{
			Status:   "degraded",
			Database: "down",
			Hint:     hintStorageUnavailable,
		}})
	default:
		s.logger.Warn("health check de base de datos fallido", logError(err))
		writeJSON(w, http.StatusServiceUnavailable, envelope{Data: healthResponse{
			Status:   "degraded",
			Database: "down",
			Hint:     hintStorageUnavailable,
		}})
	}
}
