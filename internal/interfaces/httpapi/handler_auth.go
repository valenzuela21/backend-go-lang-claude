package httpapi

import (
	"fmt"
	"net/http"

	"backend/internal/domain"
)

// handleRegister da de alta una empresa con su primer usuario administrador.
// Es el unico endpoint publico de escritura: permite arrancar la plataforma
// cuando todavia no existe ningun usuario.
//
// POST /api/v1/auth/register
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	result, err := s.auth.Register(r.Context(), req.toInput())
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusCreated, registerResponse{
		Company: result.Company,
		User:    newUserResponse(result.User),
	})
}

// handleLogin valida credenciales y emite un token de acceso.
//
// POST /api/v1/auth/login
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, r, s.logger, err)
		return
	}
	if req.Email == "" || req.Password == "" {
		writeError(w, r, s.logger, domain.ValidationErrors{
			{Field: "email", Message: "es obligatorio"},
			{Field: "password", Message: "es obligatoria"},
		})
		return
	}

	result, err := s.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusOK, tokenResponse{
		Token:     result.Token,
		TokenType: "Bearer",
		ExpiresAt: result.ExpiresAt,
		User:      newUserResponse(result.User),
	})
}

// handleMe devuelve el usuario autenticado.
//
// GET /api/v1/auth/me
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	identity, ok := IdentityFromContext(r.Context())
	if !ok {
		writeError(w, r, s.logger, fmt.Errorf("%w: identidad ausente", domain.ErrUnauthorized))
		return
	}

	user, err := s.auth.Me(r.Context(), identity)
	if err != nil {
		writeError(w, r, s.logger, err)
		return
	}

	writeData(w, http.StatusOK, newUserResponse(user))
}
