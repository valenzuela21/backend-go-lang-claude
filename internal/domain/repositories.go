package domain

import (
	"context"

	"github.com/google/uuid"
)

// Page describe la paginacion solicitada. Las interfaces las declara el dominio
// y las implementa infrastructure (las dependencias apuntan hacia el dominio).
type Page struct {
	Number int // 1-based
	Size   int
}

// DefaultPageSize y MaxPageSize acotan el tamanio de pagina aceptado.
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Normalize ajusta valores fuera de rango a los limites soportados.
func (p Page) Normalize() Page {
	if p.Number < 1 {
		p.Number = 1
	}
	if p.Size <= 0 {
		p.Size = DefaultPageSize
	}
	if p.Size > MaxPageSize {
		p.Size = MaxPageSize
	}
	return p
}

// Offset calcula el desplazamiento SQL correspondiente a la pagina.
func (p Page) Offset() int {
	n := p.Normalize()
	return (n.Number - 1) * n.Size
}

// Limit devuelve el tamanio de pagina efectivo.
func (p Page) Limit() int {
	return p.Normalize().Size
}

// CompanyFilter acota el listado de empresas.
type CompanyFilter struct {
	Search   string
	IsActive *bool
	Page     Page
}

// VehicleFilter acota el listado de vehiculos.
// CompanyID lo impone siempre la capa de aplicacion a partir del token.
type VehicleFilter struct {
	CompanyID uuid.UUID
	FleetID   *uuid.UUID
	Status    *VehicleStatus
	Plate     string
	Page      Page
}

// CompanyRepository abstrae la persistencia de empresas.
type CompanyRepository interface {
	Create(ctx context.Context, c *Company) error
	GetByID(ctx context.Context, id uuid.UUID) (*Company, error)
	GetByTaxID(ctx context.Context, taxID string) (*Company, error)
	Update(ctx context.Context, c *Company) error
	List(ctx context.Context, f CompanyFilter) ([]Company, int, error)
}

// UserRepository abstrae la persistencia de usuarios.
type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	TouchLastLogin(ctx context.Context, id uuid.UUID) error
}

// VehicleRepository abstrae la persistencia de vehiculos.
// Todas las operaciones por id reciben companyID para garantizar
// el aislamiento multiempresa a nivel de consulta.
type VehicleRepository interface {
	Create(ctx context.Context, v *Vehicle) error
	GetByID(ctx context.Context, companyID, id uuid.UUID) (*Vehicle, error)
	GetByPlate(ctx context.Context, companyID uuid.UUID, plate string) (*Vehicle, error)
	Update(ctx context.Context, v *Vehicle) error
	Delete(ctx context.Context, companyID, id uuid.UUID) error
	List(ctx context.Context, f VehicleFilter) ([]Vehicle, int, error)
}

// TxManager permite ejecutar varios repositorios dentro de una transaccion.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// HealthChecker reporta el estado del almacenamiento.
type HealthChecker interface {
	Ping(ctx context.Context) error
}
