package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"backend/internal/domain"
)

// VehicleService implementa los casos de uso de vehiculos.
// Todas las operaciones se resuelven dentro de la empresa del actor.
type VehicleService struct {
	vehicles domain.VehicleRepository
}

// NewVehicleService construye el servicio de vehiculos.
func NewVehicleService(vehicles domain.VehicleRepository) *VehicleService {
	return &VehicleService{vehicles: vehicles}
}

// CreateVehicleInput son los datos de alta de un vehiculo.
type CreateVehicleInput struct {
	FleetID *uuid.UUID
	Plate   string
	Brand   string
	Model   string
	Year    int
	VIN     string
}

// Create da de alta un vehiculo en la empresa del actor.
func (s *VehicleService) Create(ctx context.Context, identity domain.Identity, in CreateVehicleInput) (*domain.Vehicle, error) {
	if !identity.CanWrite() {
		return nil, fmt.Errorf("%w: el rol %s es de solo lectura", domain.ErrForbidden, identity.Role)
	}

	vehicle, err := domain.NewVehicle(identity.CompanyID, in.FleetID, in.Plate, in.Brand, in.Model, in.VIN, in.Year)
	if err != nil {
		return nil, err
	}

	if err := s.vehicles.Create(ctx, vehicle); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return nil, fmt.Errorf("%w: ya existe un vehiculo con la placa %s", domain.ErrAlreadyExists, vehicle.Plate)
		}
		return nil, err
	}
	return vehicle, nil
}

// Get recupera un vehiculo de la empresa del actor.
func (s *VehicleService) Get(ctx context.Context, identity domain.Identity, id uuid.UUID) (*domain.Vehicle, error) {
	return s.vehicles.GetByID(ctx, identity.CompanyID, id)
}

// Update modifica un vehiculo de la empresa del actor.
func (s *VehicleService) Update(ctx context.Context, identity domain.Identity, id uuid.UUID, in domain.VehicleUpdate) (*domain.Vehicle, error) {
	if !identity.CanWrite() {
		return nil, fmt.Errorf("%w: el rol %s es de solo lectura", domain.ErrForbidden, identity.Role)
	}

	vehicle, err := s.vehicles.GetByID(ctx, identity.CompanyID, id)
	if err != nil {
		return nil, err
	}
	if err := vehicle.Apply(in); err != nil {
		return nil, err
	}
	if err := s.vehicles.Update(ctx, vehicle); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			return nil, fmt.Errorf("%w: ya existe un vehiculo con la placa %s", domain.ErrAlreadyExists, vehicle.Plate)
		}
		return nil, err
	}
	return vehicle, nil
}

// Delete elimina un vehiculo de la empresa del actor.
func (s *VehicleService) Delete(ctx context.Context, identity domain.Identity, id uuid.UUID) error {
	// Eliminar es una operacion administrativa.
	if !identity.IsPlatformAdmin() && identity.Role != domain.RoleCompanyAdmin {
		return fmt.Errorf("%w: se requiere rol company_admin", domain.ErrForbidden)
	}
	return s.vehicles.Delete(ctx, identity.CompanyID, id)
}

// List devuelve los vehiculos de la empresa del actor.
func (s *VehicleService) List(ctx context.Context, identity domain.Identity, f domain.VehicleFilter) (*ListResult[domain.Vehicle], error) {
	// El filtro de empresa lo impone el servicio, nunca el cliente.
	f.CompanyID = identity.CompanyID
	f.Page = f.Page.Normalize()

	items, total, err := s.vehicles.List(ctx, f)
	if err != nil {
		return nil, err
	}
	return &ListResult[domain.Vehicle]{Items: items, Total: total, Page: f.Page}, nil
}
