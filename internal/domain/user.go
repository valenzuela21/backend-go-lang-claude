package domain

import (
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Role identifica el rol RBAC de un usuario dentro de su empresa.
type Role string

const (
	// RolePlatformAdmin administra la plataforma completa y todas las empresas.
	RolePlatformAdmin Role = "platform_admin"
	// RoleCompanyAdmin administra una unica empresa.
	RoleCompanyAdmin Role = "company_admin"
	// RoleOperator opera la flota de su empresa sin tareas administrativas.
	RoleOperator Role = "operator"
	// RoleViewer solo consulta informacion de su empresa.
	RoleViewer Role = "viewer"
)

// Valid indica si el rol es uno de los soportados.
func (r Role) Valid() bool {
	switch r {
	case RolePlatformAdmin, RoleCompanyAdmin, RoleOperator, RoleViewer:
		return true
	default:
		return false
	}
}

// CanManageCompanies indica si el rol puede crear o listar empresas ajenas.
func (r Role) CanManageCompanies() bool {
	return r == RolePlatformAdmin
}

// CanWrite indica si el rol puede modificar datos de negocio.
func (r Role) CanWrite() bool {
	return r == RolePlatformAdmin || r == RoleCompanyAdmin || r == RoleOperator
}

// User representa a una persona con acceso al portal.
// Siempre pertenece a una empresa, incluso el administrador de plataforma.
type User struct {
	ID           uuid.UUID  `json:"id"`
	CompanyID    uuid.UUID  `json:"company_id"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	FullName     string     `json:"full_name"`
	Role         Role       `json:"role"`
	IsActive     bool       `json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// NewUser construye un usuario validado. El hash de la contrasena se calcula
// en la capa de aplicacion: el dominio nunca maneja la contrasena en claro.
func NewUser(companyID uuid.UUID, email, fullName, passwordHash string, role Role) (*User, error) {
	now := time.Now().UTC()
	u := &User{
		ID:           uuid.New(),
		CompanyID:    companyID,
		Email:        strings.ToLower(strings.TrimSpace(email)),
		PasswordHash: passwordHash,
		FullName:     strings.TrimSpace(fullName),
		Role:         role,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := u.Validate(); err != nil {
		return nil, err
	}
	return u, nil
}

// Validate aplica las reglas de negocio de la entidad.
func (u *User) Validate() error {
	var errs ValidationErrors

	if u.CompanyID == uuid.Nil {
		errs.add("company_id", "es obligatorio")
	}

	if u.Email == "" {
		errs.add("email", "es obligatorio")
	} else if _, err := mail.ParseAddress(u.Email); err != nil {
		errs.add("email", "no es una direccion valida")
	}

	switch {
	case u.FullName == "":
		errs.add("full_name", "es obligatorio")
	case len(u.FullName) > 150:
		errs.add("full_name", "no puede exceder 150 caracteres")
	}

	if u.PasswordHash == "" {
		errs.add("password", "es obligatoria")
	}

	if !u.Role.Valid() {
		errs.add("role", "debe ser platform_admin, company_admin, operator o viewer")
	}

	return errs.orNil()
}

// ValidatePasswordPolicy verifica la contrasena en claro antes de hashearla.
func ValidatePasswordPolicy(password string) error {
	var errs ValidationErrors
	switch {
	case password == "":
		errs.add("password", "es obligatoria")
	case len(password) < 8:
		errs.add("password", "debe tener al menos 8 caracteres")
	case len(password) > 72:
		// bcrypt trunca silenciosamente despues de 72 bytes.
		errs.add("password", "no puede exceder 72 caracteres")
	}
	return errs.orNil()
}
