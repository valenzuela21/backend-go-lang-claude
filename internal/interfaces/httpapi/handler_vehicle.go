package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"backend/internal/domain"
)

// handleListVehicles lista los vehiculos de la empresa del actor.
//
// GET /api/v1/vehicles?page&page_size&status&plate&fleet_id
func (s *Server) handleListVehicles(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	filter := domain.VehicleFilter{
		Plate: strings.TrimSpace(r.URL.Query().Get("plate")),
		Page:  queryPage(r),
	}

	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		status := domain.VehicleStatus(strings.ToLower(raw))
		if !status.Valid() {
			writeError(w, r, s.logger, domain.ValidationErrors{
				{Field: "status", Message: "debe ser active, inactive o maintenance"},
			})
			return
		}
		filter.Status = &status
	}

	if raw := strings.TrimSpace(r.URL.Query().Get("fleet_id")); raw != "" {
		id, err := parseUUID(raw, "fleet_id")
		if err != nil {
			writeError(w, r, s.logger, err)
			return
		}
		filter.FleetID = &id
	}

	result, err := s.vehicles.List(r.Context(), identity, filter)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeList(w, result)
}

// handleCreateVehicle da de alta un vehiculo en la empresa del actor.
//
// POST /api/v1/vehicles
func (s *Server) handleCreateVehicle(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	var req createVehicleRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	in, err := req.toInput()
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	vehicle, err := s.vehicles.Create(r.Context(), identity, in)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusCreated, vehicle)
}

// handleGetVehicle recupera un vehiculo por identificador.
//
// GET /api/v1/vehicles/{id}
func (s *Server) handleGetVehicle(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	vehicle, err := s.vehicles.Get(r.Context(), identity, id)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusOK, vehicle)
}

// handleUpdateVehicle modifica un vehiculo existente.
//
// PATCH /api/v1/vehicles/{id}
func (s *Server) handleUpdateVehicle(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	var req updateVehicleRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	update, err := req.toUpdate()
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	vehicle, err := s.vehicles.Update(r.Context(), identity, id, update)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusOK, vehicle)
}

// handleDeleteVehicle elimina un vehiculo.
//
// DELETE /api/v1/vehicles/{id}
func (s *Server) handleDeleteVehicle(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	if err := s.vehicles.Delete(r.Context(), identity, id); err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
