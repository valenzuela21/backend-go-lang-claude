package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"backend/internal/domain"
)

// CompanyRepository implementa domain.CompanyRepository sobre PostgreSQL.
type CompanyRepository struct {
	db *DB
}

// NewCompanyRepository construye el repositorio de empresas.
func NewCompanyRepository(db *DB) *CompanyRepository {
	return &CompanyRepository{db: db}
}

const companyColumns = `id, name, tax_id, email, phone, is_active, created_at, updated_at`

// Create inserta una empresa.
func (r *CompanyRepository) Create(ctx context.Context, c *domain.Company) error {
	q, err := r.db.querier(ctx)
	if err != nil {
		return err
	}

	const query = `
		INSERT INTO companies (` + companyColumns + `)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err = q.Exec(ctx, query,
		c.ID, c.Name, c.TaxID, c.Email, c.Phone, c.IsActive, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insertando empresa: %w", translateError(err))
	}
	return nil
}

// GetByID recupera una empresa por identificador.
func (r *CompanyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, err
	}

	const query = `SELECT ` + companyColumns + ` FROM companies WHERE id = $1`

	c, err := scanCompany(q.QueryRow(ctx, query, id))
	if err != nil {
		return nil, fmt.Errorf("consultando empresa: %w", translateError(err))
	}
	return c, nil
}

// GetByTaxID recupera una empresa por su identificacion tributaria.
func (r *CompanyRepository) GetByTaxID(ctx context.Context, taxID string) (*domain.Company, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, err
	}

	const query = `SELECT ` + companyColumns + ` FROM companies WHERE tax_id = $1`

	c, err := scanCompany(q.QueryRow(ctx, query, strings.ToUpper(strings.TrimSpace(taxID))))
	if err != nil {
		return nil, fmt.Errorf("consultando empresa por tax_id: %w", translateError(err))
	}
	return c, nil
}

// Update persiste los campos modificables de una empresa.
func (r *CompanyRepository) Update(ctx context.Context, c *domain.Company) error {
	q, err := r.db.querier(ctx)
	if err != nil {
		return err
	}

	const query = `
		UPDATE companies
		   SET name = $2, email = $3, phone = $4, is_active = $5, updated_at = $6
		 WHERE id = $1`

	tag, err := q.Exec(ctx, query, c.ID, c.Name, c.Email, c.Phone, c.IsActive, c.UpdatedAt)
	if err != nil {
		return fmt.Errorf("actualizando empresa: %w", translateError(err))
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// List devuelve las empresas que cumplen el filtro junto al total de coincidencias.
func (r *CompanyRepository) List(ctx context.Context, f domain.CompanyFilter) ([]domain.Company, int, error) {
	q, err := r.db.querier(ctx)
	if err != nil {
		return nil, 0, err
	}

	conditions := []string{"TRUE"}
	args := []any{}

	if s := strings.TrimSpace(f.Search); s != "" {
		args = append(args, "%"+s+"%")
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR tax_id ILIKE $%d)", len(args), len(args)))
	}
	if f.IsActive != nil {
		args = append(args, *f.IsActive)
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", len(args)))
	}

	// count(*) OVER() evita una segunda consulta para el total.
	args = append(args, f.Page.Limit(), f.Page.Offset())
	query := fmt.Sprintf(`
		SELECT %s, count(*) OVER() AS total
		  FROM companies
		 WHERE %s
		 ORDER BY created_at DESC, id
		 LIMIT $%d OFFSET $%d`,
		companyColumns, strings.Join(conditions, " AND "), len(args)-1, len(args))

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listando empresas: %w", translateError(err))
	}
	defer rows.Close()

	companies := make([]domain.Company, 0, f.Page.Limit())
	total := 0
	for rows.Next() {
		var c domain.Company
		if err := rows.Scan(&c.ID, &c.Name, &c.TaxID, &c.Email, &c.Phone,
			&c.IsActive, &c.CreatedAt, &c.UpdatedAt, &total); err != nil {
			return nil, 0, fmt.Errorf("leyendo empresa: %w", translateError(err))
		}
		companies = append(companies, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("listando empresas: %w", translateError(err))
	}
	return companies, total, nil
}

// rowScanner abstrae pgx.Row y pgx.Rows para reutilizar el escaneo.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanCompany(row rowScanner) (*domain.Company, error) {
	var c domain.Company
	err := row.Scan(&c.ID, &c.Name, &c.TaxID, &c.Email, &c.Phone,
		&c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}
