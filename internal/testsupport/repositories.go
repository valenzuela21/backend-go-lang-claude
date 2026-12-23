// Package testsupport contiene implementaciones en memoria de los
// repositorios del dominio. Existe unicamente para las pruebas: permite
// ejercitar casos de uso y handlers sin una base de datos real.
//
// No debe usarse desde cmd/ ni desde codigo de produccion.
package testsupport

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"backend/internal/domain"
)

// CompanyRepo es un domain.CompanyRepository en memoria.
type CompanyRepo struct {
	mu    sync.RWMutex
	items map[uuid.UUID]domain.Company
	// FailWith fuerza el error indicado en toda operacion. Sirve para probar
	// la traduccion de errores de infraestructura (por ejemplo, 503).
	FailWith error
}

// NewCompanyRepo construye el repositorio en memoria.
func NewCompanyRepo() *CompanyRepo {
	return &CompanyRepo{items: make(map[uuid.UUID]domain.Company)}
}

// Create inserta una empresa, validando la unicidad de tax_id.
func (r *CompanyRepo) Create(_ context.Context, c *domain.Company) error {
	if r.FailWith != nil {
		return r.FailWith
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.items {
		if existing.TaxID == c.TaxID {
			return domain.ErrAlreadyExists
		}
	}
	r.items[c.ID] = *c
	return nil
}

// GetByID recupera una empresa por identificador.
func (r *CompanyRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Company, error) {
	if r.FailWith != nil {
		return nil, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.items[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &c, nil
}

// GetByTaxID recupera una empresa por identificacion tributaria.
func (r *CompanyRepo) GetByTaxID(_ context.Context, taxID string) (*domain.Company, error) {
	if r.FailWith != nil {
		return nil, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, c := range r.items {
		if c.TaxID == strings.ToUpper(strings.TrimSpace(taxID)) {
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

// Update reemplaza una empresa existente.
func (r *CompanyRepo) Update(_ context.Context, c *domain.Company) error {
	if r.FailWith != nil {
		return r.FailWith
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.items[c.ID]; !ok {
		return domain.ErrNotFound
	}
	r.items[c.ID] = *c
	return nil
}

// List devuelve las empresas que cumplen el filtro, paginadas.
func (r *CompanyRepo) List(_ context.Context, f domain.CompanyFilter) ([]domain.Company, int, error) {
	if r.FailWith != nil {
		return nil, 0, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matched []domain.Company
	for _, c := range r.items {
		if f.Search != "" &&
			!strings.Contains(strings.ToLower(c.Name), strings.ToLower(f.Search)) &&
			!strings.Contains(strings.ToLower(c.TaxID), strings.ToLower(f.Search)) {
			continue
		}
		if f.IsActive != nil && c.IsActive != *f.IsActive {
			continue
		}
		matched = append(matched, c)
	}

	sort.Slice(matched, func(i, j int) bool { return matched[i].Name < matched[j].Name })
	return paginate(matched, f.Page), len(matched), nil
}

// UserRepo es un domain.UserRepository en memoria.
type UserRepo struct {
	mu       sync.RWMutex
	items    map[uuid.UUID]domain.User
	FailWith error
}

// NewUserRepo construye el repositorio en memoria.
func NewUserRepo() *UserRepo {
	return &UserRepo{items: make(map[uuid.UUID]domain.User)}
}

// Create inserta un usuario, validando la unicidad del correo.
func (r *UserRepo) Create(_ context.Context, u *domain.User) error {
	if r.FailWith != nil {
		return r.FailWith
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.items {
		if existing.Email == u.Email {
			return domain.ErrAlreadyExists
		}
	}
	r.items[u.ID] = *u
	return nil
}

// GetByID recupera un usuario por identificador.
func (r *UserRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	if r.FailWith != nil {
		return nil, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, ok := r.items[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &u, nil
}

// GetByEmail recupera un usuario por correo.
func (r *UserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	if r.FailWith != nil {
		return nil, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	normalized := strings.ToLower(strings.TrimSpace(email))
	for _, u := range r.items {
		if u.Email == normalized {
			return &u, nil
		}
	}
	return nil, domain.ErrNotFound
}

// TouchLastLogin registra la fecha del ultimo acceso.
func (r *UserRepo) TouchLastLogin(_ context.Context, id uuid.UUID) error {
	if r.FailWith != nil {
		return r.FailWith
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.items[id]
	if !ok {
		return domain.ErrNotFound
	}
	now := time.Now().UTC()
	u.LastLoginAt = &now
	r.items[id] = u
	return nil
}

// VehicleRepo es un domain.VehicleRepository en memoria.
type VehicleRepo struct {
	mu       sync.RWMutex
	items    map[uuid.UUID]domain.Vehicle
	FailWith error
}

// NewVehicleRepo construye el repositorio en memoria.
func NewVehicleRepo() *VehicleRepo {
	return &VehicleRepo{items: make(map[uuid.UUID]domain.Vehicle)}
}

// Create inserta un vehiculo, validando la unicidad de placa por empresa.
func (r *VehicleRepo) Create(_ context.Context, v *domain.Vehicle) error {
	if r.FailWith != nil {
		return r.FailWith
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.items {
		if existing.CompanyID == v.CompanyID && existing.Plate == v.Plate {
			return domain.ErrAlreadyExists
		}
	}
	r.items[v.ID] = *v
	return nil
}

// GetByID recupera un vehiculo de una empresa concreta.
func (r *VehicleRepo) GetByID(_ context.Context, companyID, id uuid.UUID) (*domain.Vehicle, error) {
	if r.FailWith != nil {
		return nil, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	v, ok := r.items[id]
	if !ok || v.CompanyID != companyID {
		return nil, domain.ErrNotFound
	}
	return &v, nil
}

// GetByPlate recupera un vehiculo por placa dentro de una empresa.
func (r *VehicleRepo) GetByPlate(_ context.Context, companyID uuid.UUID, plate string) (*domain.Vehicle, error) {
	if r.FailWith != nil {
		return nil, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	normalized := domain.NormalizePlate(plate)
	for _, v := range r.items {
		if v.CompanyID == companyID && v.Plate == normalized {
			return &v, nil
		}
	}
	return nil, domain.ErrNotFound
}

// Update reemplaza un vehiculo existente.
func (r *VehicleRepo) Update(_ context.Context, v *domain.Vehicle) error {
	if r.FailWith != nil {
		return r.FailWith
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.items[v.ID]
	if !ok || existing.CompanyID != v.CompanyID {
		return domain.ErrNotFound
	}
	for id, other := range r.items {
		if id != v.ID && other.CompanyID == v.CompanyID && other.Plate == v.Plate {
			return domain.ErrAlreadyExists
		}
	}
	r.items[v.ID] = *v
	return nil
}

// Delete elimina un vehiculo de una empresa concreta.
func (r *VehicleRepo) Delete(_ context.Context, companyID, id uuid.UUID) error {
	if r.FailWith != nil {
		return r.FailWith
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	v, ok := r.items[id]
	if !ok || v.CompanyID != companyID {
		return domain.ErrNotFound
	}
	delete(r.items, id)
	return nil
}

// List devuelve los vehiculos que cumplen el filtro, paginados.
func (r *VehicleRepo) List(_ context.Context, f domain.VehicleFilter) ([]domain.Vehicle, int, error) {
	if r.FailWith != nil {
		return nil, 0, r.FailWith
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	var matched []domain.Vehicle
	for _, v := range r.items {
		if v.CompanyID != f.CompanyID {
			continue
		}
		if f.Status != nil && v.Status != *f.Status {
			continue
		}
		if f.FleetID != nil && (v.FleetID == nil || *v.FleetID != *f.FleetID) {
			continue
		}
		if p := domain.NormalizePlate(f.Plate); p != "" && !strings.Contains(v.Plate, p) {
			continue
		}
		matched = append(matched, v)
	}

	sort.Slice(matched, func(i, j int) bool { return matched[i].Plate < matched[j].Plate })
	return paginate(matched, f.Page), len(matched), nil
}

// TxManager ejecuta la funcion sin transaccion real.
// Si FailWith no es nil, falla antes de invocarla.
type TxManager struct {
	FailWith error
	// Calls cuenta cuantas veces se abrio una transaccion.
	Calls int
}

// NewTxManager construye el gestor de transacciones de prueba.
func NewTxManager() *TxManager { return &TxManager{} }

// WithinTx ejecuta fn directamente.
func (t *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if t.FailWith != nil {
		return t.FailWith
	}
	t.Calls++
	return fn(ctx)
}

// HealthChecker simula el estado del almacenamiento.
type HealthChecker struct {
	Err error
}

// Ping devuelve el error configurado.
func (h HealthChecker) Ping(context.Context) error { return h.Err }

// paginate recorta un listado segun la pagina solicitada.
func paginate[T any](items []T, page domain.Page) []T {
	offset := page.Offset()
	if offset >= len(items) {
		return []T{}
	}
	end := min(offset+page.Limit(), len(items))
	return items[offset:end]
}
