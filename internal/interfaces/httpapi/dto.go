package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"backend/internal/application"
	"backend/internal/domain"
)

// --- Peticiones ---

type registerRequest struct {
	CompanyName  string `json:"company_name"`
	TaxID        string `json:"tax_id"`
	CompanyEmail string `json:"company_email"`
	CompanyPhone string `json:"company_phone"`
	AdminName    string `json:"admin_name"`
	AdminEmail   string `json:"admin_email"`
	Password     string `json:"password"`
}

func (req registerRequest) toInput() application.RegisterInput {
	return application.RegisterInput{
		CompanyName:  req.CompanyName,
		TaxID:        req.TaxID,
		CompanyEmail: req.CompanyEmail,
		CompanyPhone: req.CompanyPhone,
		AdminName:    req.AdminName,
		AdminEmail:   req.AdminEmail,
		Password:     req.Password,
	}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type createCompanyRequest struct {
	Name  string `json:"name"`
	TaxID string `json:"tax_id"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

func (req createCompanyRequest) toInput() application.CreateCompanyInput {
	return application.CreateCompanyInput{
		Name:  req.Name,
		TaxID: req.TaxID,
		Email: req.Email,
		Phone: req.Phone,
	}
}

type createVehicleRequest struct {
	FleetID *string `json:"fleet_id"`
	Plate   string  `json:"plate"`
	Brand   string  `json:"brand"`
	Model   string  `json:"model"`
	Year    int     `json:"year"`
	VIN     string  `json:"vin"`
}

func (req createVehicleRequest) toInput() (application.CreateVehicleInput, error) {
	in := application.CreateVehicleInput{
		Plate: req.Plate,
		Brand: req.Brand,
		Model: req.Model,
		Year:  req.Year,
		VIN:   req.VIN,
	}
	if req.FleetID != nil && strings.TrimSpace(*req.FleetID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*req.FleetID))
		if err != nil {
			return in, fmt.Errorf("%w: fleet_id no es un UUID valido", domain.ErrInvalidInput)
		}
		in.FleetID = &id
	}
	return in, nil
}

type updateVehicleRequest struct {
	FleetID *string `json:"fleet_id"`
	Plate   *string `json:"plate"`
	Brand   *string `json:"brand"`
	Model   *string `json:"model"`
	Year    *int    `json:"year"`
	VIN     *string `json:"vin"`
	Status  *string `json:"status"`
}

func (req updateVehicleRequest) toUpdate() (domain.VehicleUpdate, error) {
	u := domain.VehicleUpdate{
		Plate: req.Plate,
		Brand: req.Brand,
		Model: req.Model,
		Year:  req.Year,
		VIN:   req.VIN,
	}
	if req.FleetID != nil {
		if trimmed := strings.TrimSpace(*req.FleetID); trimmed != "" {
			id, err := uuid.Parse(trimmed)
			if err != nil {
				return u, fmt.Errorf("%w: fleet_id no es un UUID valido", domain.ErrInvalidInput)
			}
			u.FleetID = &id
		}
	}
	if req.Status != nil {
		status := domain.VehicleStatus(strings.ToLower(strings.TrimSpace(*req.Status)))
		u.Status = &status
	}
	return u, nil
}

// --- Respuestas ---

type tokenResponse struct {
	Token     string       `json:"token"`
	TokenType string       `json:"token_type"`
	ExpiresAt time.Time    `json:"expires_at"`
	User      userResponse `json:"user"`
}

type userResponse struct {
	ID        uuid.UUID   `json:"id"`
	CompanyID uuid.UUID   `json:"company_id"`
	Email     string      `json:"email"`
	FullName  string      `json:"full_name"`
	Role      domain.Role `json:"role"`
	IsActive  bool        `json:"is_active"`
}

func newUserResponse(u *domain.User) userResponse {
	return userResponse{
		ID:        u.ID,
		CompanyID: u.CompanyID,
		Email:     u.Email,
		FullName:  u.FullName,
		Role:      u.Role,
		IsActive:  u.IsActive,
	}
}

type registerResponse struct {
	Company *domain.Company `json:"company"`
	User    userResponse    `json:"user"`
}

type healthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Hint     string `json:"hint,omitempty"`
	Version  string `json:"version,omitempty"`
}

// --- Utilidades de parseo ---

// parseUUID valida un UUID y reporta el campo afectado.
func parseUUID(raw, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: %s no es un UUID valido", domain.ErrInvalidInput, name)
	}
	return id, nil
}

// pathUUID extrae y valida un UUID de la ruta.
func pathUUID(r *http.Request, name string) (uuid.UUID, error) {
	return parseUUID(r.PathValue(name), name)
}

// queryPage extrae la paginacion de la query string.
func queryPage(r *http.Request) domain.Page {
	q := r.URL.Query()
	page := domain.Page{Number: 1, Size: domain.DefaultPageSize}

	if v := strings.TrimSpace(q.Get("page")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			page.Number = n
		}
	}
	if v := strings.TrimSpace(q.Get("page_size")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			page.Size = n
		}
	}
	return page.Normalize()
}

// queryBool extrae un booleano opcional de la query string.
func queryBool(r *http.Request, name string) *bool {
	v := strings.TrimSpace(r.URL.Query().Get(name))
	if v == "" {
		return nil
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return nil
	}
	return &parsed
}
