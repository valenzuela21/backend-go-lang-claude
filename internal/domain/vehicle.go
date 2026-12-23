package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// VehicleStatus representa el estado operativo de un vehiculo.
type VehicleStatus string

const (
	// VehicleStatusActive indica un vehiculo operativo.
	VehicleStatusActive VehicleStatus = "active"
	// VehicleStatusInactive indica un vehiculo fuera de servicio.
	VehicleStatusInactive VehicleStatus = "inactive"
	// VehicleStatusMaintenance indica un vehiculo en mantenimiento.
	VehicleStatusMaintenance VehicleStatus = "maintenance"
)

// Valid indica si el estado es uno de los soportados.
func (s VehicleStatus) Valid() bool {
	switch s {
	case VehicleStatusActive, VehicleStatusInactive, VehicleStatusMaintenance:
		return true
	default:
		return false
	}
}

// Vehicle representa un vehiculo de la flota de una empresa.
// Regla de negocio: todo vehiculo pertenece a una empresa; la flota es opcional.
type Vehicle struct {
	ID        uuid.UUID     `json:"id"`
	CompanyID uuid.UUID     `json:"company_id"`
	FleetID   *uuid.UUID    `json:"fleet_id"`
	Plate     string        `json:"plate"`
	Brand     string        `json:"brand"`
	Model     string        `json:"model"`
	Year      int           `json:"year"`
	VIN       string        `json:"vin"`
	Status    VehicleStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// NewVehicle construye un vehiculo validado y listo para persistir.
func NewVehicle(companyID uuid.UUID, fleetID *uuid.UUID, plate, brand, model, vin string, year int) (*Vehicle, error) {
	now := time.Now().UTC()
	v := &Vehicle{
		ID:        uuid.New(),
		CompanyID: companyID,
		FleetID:   fleetID,
		Plate:     NormalizePlate(plate),
		Brand:     strings.TrimSpace(brand),
		Model:     strings.TrimSpace(model),
		Year:      year,
		VIN:       strings.ToUpper(strings.TrimSpace(vin)),
		Status:    VehicleStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := v.Validate(); err != nil {
		return nil, err
	}
	return v, nil
}

// NormalizePlate deja la placa en mayusculas y sin espacios ni guiones,
// para que la unicidad por empresa sea consistente.
func NormalizePlate(plate string) string {
	replacer := strings.NewReplacer(" ", "", "-", "")
	return strings.ToUpper(replacer.Replace(strings.TrimSpace(plate)))
}

// Validate aplica las reglas de negocio de la entidad.
func (v *Vehicle) Validate() error {
	var errs ValidationErrors

	if v.CompanyID == uuid.Nil {
		errs.add("company_id", "es obligatorio")
	}

	switch {
	case v.Plate == "":
		errs.add("plate", "es obligatoria")
	case len(v.Plate) < 4:
		errs.add("plate", "debe tener al menos 4 caracteres")
	case len(v.Plate) > 20:
		errs.add("plate", "no puede exceder 20 caracteres")
	}

	if len(v.Brand) > 60 {
		errs.add("brand", "no puede exceder 60 caracteres")
	}
	if len(v.Model) > 60 {
		errs.add("model", "no puede exceder 60 caracteres")
	}

	if v.Year != 0 {
		currentYear := time.Now().UTC().Year()
		if v.Year < 1900 || v.Year > currentYear+1 {
			errs.add("year", "debe estar entre 1900 y el proximo anio")
		}
	}

	if v.VIN != "" && (len(v.VIN) < 11 || len(v.VIN) > 17) {
		errs.add("vin", "debe tener entre 11 y 17 caracteres")
	}

	if !v.Status.Valid() {
		errs.add("status", "debe ser active, inactive o maintenance")
	}

	if v.FleetID != nil && *v.FleetID == uuid.Nil {
		errs.add("fleet_id", "no es un identificador valido")
	}

	return errs.orNil()
}

// VehicleUpdate contiene los campos modificables de un vehiculo.
// Los punteros nil representan "no modificar".
type VehicleUpdate struct {
	FleetID *uuid.UUID     `json:"fleet_id"`
	Plate   *string        `json:"plate"`
	Brand   *string        `json:"brand"`
	Model   *string        `json:"model"`
	Year    *int           `json:"year"`
	VIN     *string        `json:"vin"`
	Status  *VehicleStatus `json:"status"`
}

// Apply vuelca los cambios sobre el vehiculo y revalida el resultado.
func (v *Vehicle) Apply(u VehicleUpdate) error {
	if u.FleetID != nil {
		v.FleetID = u.FleetID
	}
	if u.Plate != nil {
		v.Plate = NormalizePlate(*u.Plate)
	}
	if u.Brand != nil {
		v.Brand = strings.TrimSpace(*u.Brand)
	}
	if u.Model != nil {
		v.Model = strings.TrimSpace(*u.Model)
	}
	if u.Year != nil {
		v.Year = *u.Year
	}
	if u.VIN != nil {
		v.VIN = strings.ToUpper(strings.TrimSpace(*u.VIN))
	}
	if u.Status != nil {
		v.Status = *u.Status
	}
	v.UpdatedAt = time.Now().UTC()
	return v.Validate()
}
