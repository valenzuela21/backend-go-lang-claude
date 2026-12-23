package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"backend/internal/domain"
)

// handleListCompanies lista las empresas visibles para el actor.
//
// GET /api/v1/companies
func (s *Server) handleListCompanies(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	filter := domain.CompanyFilter{
		Search:   strings.TrimSpace(r.URL.Query().Get("search")),
		IsActive: queryBool(r, "is_active"),
		Page:     queryPage(r),
	}

	result, err := s.companies.List(r.Context(), identity, filter)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeList(w, result)
}

// handleCreateCompany da de alta una empresa (solo platform_admin).
//
// POST /api/v1/companies
func (s *Server) handleCreateCompany(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	var req createCompanyRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	company, err := s.companies.Create(r.Context(), identity, req.toInput())
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusCreated, company)
}

// handleGetCompany recupera una empresa por identificador.
//
// GET /api/v1/companies/{id}
func (s *Server) handleGetCompany(w http.ResponseWriter, r *http.Request) {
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

	company, err := s.companies.Get(r.Context(), identity, id)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusOK, company)
}

// handleUpdateCompany modifica una empresa existente.
//
// PATCH /api/v1/companies/{id}
func (s *Server) handleUpdateCompany(w http.ResponseWriter, r *http.Request) {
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

	var update domain.CompanyUpdate
	if err := decodeJSON(w, r, &update); err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	company, err := s.companies.Update(r.Context(), identity, id, update)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusOK, company)
}
