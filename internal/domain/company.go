package domain

import (
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Company representa una organizacion cliente de la plataforma.
// Es la raiz del aislamiento multiempresa: toda entidad de negocio le pertenece.
type Company struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	TaxID     string    `json:"tax_id"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewCompany construye una empresa validada y lista para persistir.
func NewCompany(name, taxID, email, phone string) (*Company, error) {
	now := time.Now().UTC()
	c := &Company{
		ID:        uuid.New(),
		Name:      strings.TrimSpace(name),
		TaxID:     strings.ToUpper(strings.TrimSpace(taxID)),
		Email:     strings.ToLower(strings.TrimSpace(email)),
		Phone:     strings.TrimSpace(phone),
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}

// Validate aplica las reglas de negocio de la entidad.
func (c *Company) Validate() error {
	var errs ValidationErrors

	switch {
	case c.Name == "":
		errs.add("name", "es obligatorio")
	case len(c.Name) < 2:
		errs.add("name", "debe tener al menos 2 caracteres")
	case len(c.Name) > 150:
		errs.add("name", "no puede exceder 150 caracteres")
	}

	switch {
	case c.TaxID == "":
		errs.add("tax_id", "es obligatorio")
	case len(c.TaxID) > 30:
		errs.add("tax_id", "no puede exceder 30 caracteres")
	}

	if c.Email == "" {
		errs.add("email", "es obligatorio")
	} else if _, err := mail.ParseAddress(c.Email); err != nil {
		errs.add("email", "no es una direccion valida")
	}

	if len(c.Phone) > 30 {
		errs.add("phone", "no puede exceder 30 caracteres")
	}

	return errs.orNil()
}

// CompanyUpdate contiene los campos modificables de una empresa.
// Los punteros nil representan "no modificar".
type CompanyUpdate struct {
	Name     *string `json:"name"`
	Email    *string `json:"email"`
	Phone    *string `json:"phone"`
	IsActive *bool   `json:"is_active"`
}

// Apply vuelca los cambios sobre la empresa y revalida el resultado.
func (c *Company) Apply(u CompanyUpdate) error {
	if u.Name != nil {
		c.Name = strings.TrimSpace(*u.Name)
	}
	if u.Email != nil {
		c.Email = strings.ToLower(strings.TrimSpace(*u.Email))
	}
	if u.Phone != nil {
		c.Phone = strings.TrimSpace(*u.Phone)
	}
	if u.IsActive != nil {
		c.IsActive = *u.IsActive
	}
	c.UpdatedAt = time.Now().UTC()
	return c.Validate()
}
