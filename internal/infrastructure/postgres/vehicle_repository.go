package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"backend/internal/domain"
)

// VehicleRepository implementa domain.VehicleRepository sobre PostgreSQL.
//
// Todas las consultas filtran por company_id: el aislamiento multiempresa se
// aplica en el WHERE, no solo en la capa de aplicacion.
type VehicleRepository struct {
	db *DB
}

// NewVehicleRepository construye el repositorio de vehiculos.
func NewVehicleRepository(db *DB) *VehicleRepository {
	return &VehicleRepository{db: db}
}

const vehicleColumns = `id, company_id, fleet_id, plate, brand, model, year, vin, status, created_at, updated_at`

// Create inserta un vehiculo.
func (r *VehicleRepository) Create(ctx context.Context, v *domain.Vehicle) error {
	q, err := r.db.querier(ctx)
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO vehicles (` + vehicleColumns + `)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err = q.Exec(ctx, query,
		v.ID, v.CompanyID, v.FleetID, v.Plate, v.Brand, v.Model,
		v.Year, v.VIN, string(v.Status), v.CreatedAt, v.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insertando vehiculo: %w", translateError(err))
	}
	return nil
}

// GetByID recupera un vehiculo de una empresa concreta.
func (r *VehicleRepository) GetByID(ctx context.Context, companyID, id uuid.UUID) (*domain.Vehicle, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, err
	}

	const query = `SELECT ` + vehicleColumns + ` FROM vehicles WHERE company_id = $1 AND id = $2`

	v, err := scanVehicle(q.QueryRow(ctx, query, companyID, id))
	if err != nil {
		return nil, fmt.Errorf("consultando vehiculo: %w", translateError(err))
	}
	return v, nil
}

// GetByPlate recupera un vehiculo por placa dentro de una empresa.
func (r *VehicleRepository) GetByPlate(ctx context.Context, companyID uuid.UUID, plate string) (*domain.Vehicle, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, err
	}

	const query = `SELECT ` + vehicleColumns + ` FROM vehicles WHERE company_id = $1 AND plate = $2`

	v, err := scanVehicle(q.QueryRow(ctx, query, companyID, domain.NormalizePlate(plate)))
	if err != nil {
		return nil, fmt.Errorf("consultando vehiculo por placa: %w", translateError(err))
	}
	return v, nil
}

// Update persiste los campos modificables de un vehiculo.
func (r *VehicleRepository) Update(ctx context.Context, v *domain.Vehicle) error {
	q, err := r.db.querier(ctx)
	if err != nil {
		return err
	}

	const query = `
		UPDATE vehicles
		   SET fleet_id = $3, plate = $4, brand = $5, model = $6,
		       year = $7, vin = $8, status = $9, updated_at = $10
		 WHERE company_id = $1 AND id = $2`

	tag, err := q.Exec(ctx, query,
		v.CompanyID, v.ID, v.FleetID, v.Plate, v.Brand, v.Model,
		v.Year, v.VIN, string(v.Status), v.UpdatedAt)
	if err != nil {
		return fmt.Errorf("actualizando vehiculo: %w", translateError(err))
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Delete elimina un vehiculo de una empresa concreta.
func (r *VehicleRepository) Delete(ctx context.Context, companyID, id uuid.UUID) error {
	q, err := r.db.querier(ctx)
	if err != nil {
		return err
	}

	const query = `DELETE FROM vehicles WHERE company_id = $1 AND id = $2`

	tag, err := q.Exec(ctx, query, companyID, id)
	if err != nil {
		return fmt.Errorf("eliminando vehiculo: %w", translateError(err))
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// List devuelve los vehiculos que cumplen el filtro junto al total de coincidencias.
func (r *VehicleRepository) List(ctx context.Context, f domain.VehicleFilter) ([]domain.Vehicle, int, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, 0, err
	}

	args := []any{f.CompanyID}
	conditions := []string{"company_id = $1"}

	if f.FleetID != nil {
		args = append(args, *f.FleetID)
		conditions = append(conditions, fmt.Sprintf("fleet_id = $%d", len(args)))
	}
	if f.Status != nil {
		args = append(args, string(*f.Status))
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if p := domain.NormalizePlate(f.Plate); p != "" {
		args = append(args, "%"+p+"%")
		conditions = append(conditions, fmt.Sprintf("plate LIKE $%d", len(args)))
	}

	args = append(args, f.Page.Limit(), f.Page.Offset())
	query := fmt.Sprintf(`
		SELECT %s, count(*) OVER() AS total
		  FROM vehicles
		 WHERE %s
		 ORDER BY plate
		 LIMIT $%d OFFSET $%d`,
		vehicleColumns, strings.Join(conditions, " AND "), len(args)-1, len(args))

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listando vehiculos: %w", translateError(err))
	}
	defer rows.Close()

	vehicles := make([]domain.Vehicle, 0, f.Page.Limit())
	total := 0
	for rows.Next() {
		var (
			v      domain.Vehicle
			status string
		)
		if err := rows.Scan(&v.ID, &v.CompanyID, &v.FleetID, &v.Plate, &v.Brand,
			&v.Model, &v.Year, &v.VIN, &status, &v.CreatedAt, &v.UpdatedAt, &total); err != nil {
			return nil, 0, fmt.Errorf("leyendo vehiculo: %w", translateError(err))
		}
		v.Status = domain.VehicleStatus(status)
		vehicles = append(vehicles, v)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("listando vehiculos: %w", translateError(err))
	}
	return vehicles, total, nil
}

func scanVehicle(row rowScanner) (*domain.Vehicle, error) {
	var (
		v      domain.Vehicle
		status string
	)
	err := row.Scan(&v.ID, &v.CompanyID, &v.FleetID, &v.Plate, &v.Brand,
		&v.Model, &v.Year, &v.VIN, &status, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, err
	}
	v.Status = domain.VehicleStatus(status)
	return &v, nil
}
