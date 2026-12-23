package domain

import "github.com/google/uuid"

// Identity representa al actor autenticado que ejecuta un caso de uso.
// La construye la capa HTTP a partir del token y nunca a partir del cuerpo
// o de la query de la peticion.
type Identity struct {
	UserID    uuid.UUID
	CompanyID uuid.UUID
	Role      Role
}

// IsPlatformAdmin indica si el actor administra toda la plataforma.
func (i Identity) IsPlatformAdmin() bool {
	return i.Role == RolePlatformAdmin
}

// CanAccessCompany aplica la regla de aislamiento multiempresa:
// solo el administrador de plataforma cruza fronteras de empresa.
func (i Identity) CanAccessCompany(companyID uuid.UUID) bool {
	return i.IsPlatformAdmin() || i.CompanyID == companyID
}

// CanWrite indica si el actor puede modificar datos de negocio.
func (i Identity) CanWrite() bool {
	return i.Role.CanWrite()
}
