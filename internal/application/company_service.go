package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"backend/internal/domain"
)

// ListResult es el resultado paginado de un listado.
type ListResult[T any] struct {
	Items []T
	Total int
	Page  domain.Page
}

// CompanyService implementa los casos de uso de empresas.
type CompanyService struct {
	companies domain.CompanyRepository
}

// NewCompanyService construye el servicio de empresas.
func NewCompanyService(companies domain.CompanyRepository) *CompanyService {
	return &CompanyService{companies: companies}
}

// CreateCompanyInput son los datos de alta de una empresa.
type CreateCompanyInput struct {
	Name  string
	TaxID string
	Email string
	Phone string
}

// Create da de alta una empresa. Solo el administrador de plataforma puede
// crear empresas desde este endpoint; el alta publica va por /auth/register.
func (s *CompanyService) Create(ctx context.Context, identity domain.Identity, in CreateCompanyInput) (*domain.Company, error) {
	if !identity.Role.CanManageCompanies() {
		return nil, fmt.Errorf("%w: se requiere rol platform_admin", domain.ErrForbidden)
	}

	company, err := domain.NewCompany(in.Name, in.TaxID, in.Email, in.Phone)
	if err != nil {
		return nil, err
	}

	if err := s.companies.Create(ctx, company); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return nil, fmt.Errorf("%w: ya existe una empresa con ese tax_id", domain.ErrAlreadyExists)
		}
		return nil, err
	}
	return company, nil
}

// Get recupera una empresa respetando el aislamiento multiempresa.
func (s *CompanyService) Get(ctx context.Context, identity domain.Identity, id uuid.UUID) (*domain.Company, error) {
	if !identity.CanAccessCompany(id) {
		// Se responde "no encontrado" para no revelar la existencia de empresas ajenas.
		return nil, domain.ErrNotFound
	}
	return s.companies.GetByID(ctx, id)
}

// Update modifica una empresa existente.
func (s *CompanyService) Update(ctx context.Context, identity domain.Identity, id uuid.UUID, in domain.CompanyUpdate) (*domain.Company, error) {
	if !identity.CanAccessCompany(id) {
		return nil, domain.ErrNotFound
	}
	// Dentro de su propia empresa, solo un administrador puede modificarla.
	if !identity.IsPlatformAdmin() && identity.Role != domain.RoleCompanyAdmin {
		return nil, fmt.Errorf("%w: se requiere rol company_admin", domain.ErrForbidden)
	}
	// Desactivar una empresa es una operacion de plataforma.
	if in.IsActive != nil && !identity.IsPlatformAdmin() {
		return nil, fmt.Errorf("%w: solo platform_admin puede cambiar is_active", domain.ErrForbidden)
	}

	company, err := s.companies.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := company.Apply(in); err != nil {
		return nil, err
	}
	if err := s.companies.Update(ctx, company); err != nil {
		return nil, err
	}
	return company, nil
}

// List devuelve las empresas visibles para el actor.
// Un usuario no administrador de plataforma solo se ve a si mismo.
func (s *CompanyService) List(ctx context.Context, identity domain.Identity, f domain.CompanyFilter) (*ListResult[domain.Company], error) {
	f.Page = f.Page.Normalize()

	if !identity.IsPlatformAdmin() {
		company, err := s.companies.GetByID(ctx, identity.CompanyID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return &ListResult[domain.Company]{Items: []domain.Company{}, Total: 0, Page: f.Page}, nil
			}
			return nil, err
		}
		return &ListResult[domain.Company]{
			Items: []domain.Company{*company},
			Total: 1,
			Page:  f.Page,
		}, nil
	}

	items, total, err := s.companies.List(ctx, f)
	if err != nil {
		return nil, err
	}
	return &ListResult[domain.Company]{Items: items, Total: total, Page: f.Page}, nil
}
