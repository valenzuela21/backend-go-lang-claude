package domain_test

import (
	"testing"

	"github.com/google/uuid"

	"backend/internal/domain"
)

func TestIdentityCanAccessCompany(t *testing.T) {
	t.Parallel()

	own := uuid.New()
	other := uuid.New()

	cases := []struct {
		name      string
		role      domain.Role
		target    uuid.UUID
		wantAllow bool
	}{
		{"platform_admin cruza empresas", domain.RolePlatformAdmin, other, true},
		{"company_admin solo la propia", domain.RoleCompanyAdmin, own, true},
		{"company_admin bloqueado en ajena", domain.RoleCompanyAdmin, other, false},
		{"operator solo la propia", domain.RoleOperator, own, true},
		{"operator bloqueado en ajena", domain.RoleOperator, other, false},
		{"viewer solo la propia", domain.RoleViewer, own, true},
		{"viewer bloqueado en ajena", domain.RoleViewer, other, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			identity := domain.Identity{UserID: uuid.New(), CompanyID: own, Role: tc.role}
			if got := identity.CanAccessCompany(tc.target); got != tc.wantAllow {
				t.Errorf("CanAccessCompany() = %v, se esperaba %v", got, tc.wantAllow)
			}
		})
	}
}

func TestRolePermissions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		role              domain.Role
		wantWrite         bool
		wantManageCompany bool
	}{
		{domain.RolePlatformAdmin, true, true},
		{domain.RoleCompanyAdmin, true, false},
		{domain.RoleOperator, true, false},
		{domain.RoleViewer, false, false},
	}

	for _, tc := range cases {
		t.Run(string(tc.role), func(t *testing.T) {
			t.Parallel()
			if got := tc.role.CanWrite(); got != tc.wantWrite {
				t.Errorf("CanWrite() = %v, se esperaba %v", got, tc.wantWrite)
			}
			if got := tc.role.CanManageCompanies(); got != tc.wantManageCompany {
				t.Errorf("CanManageCompanies() = %v, se esperaba %v", got, tc.wantManageCompany)
			}
			if !tc.role.Valid() {
				t.Errorf("%q deberia ser un rol valido", tc.role)
			}
		})
	}

	if domain.Role("root").Valid() {
		t.Error("un rol desconocido no deberia ser valido")
	}
}

func TestPageNormalize(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name                  string
		in                    domain.Page
		wantNumber, wantSize  int
		wantOffset, wantLimit int
	}{
		{"valores por defecto", domain.Page{}, 1, domain.DefaultPageSize, 0, domain.DefaultPageSize},
		{"pagina negativa", domain.Page{Number: -3, Size: 10}, 1, 10, 0, 10},
		{"tamanio excesivo", domain.Page{Number: 2, Size: 5000}, 2, domain.MaxPageSize, domain.MaxPageSize, domain.MaxPageSize},
		{"offset calculado", domain.Page{Number: 3, Size: 20}, 3, 20, 40, 20},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := tc.in.Normalize()
			if got.Number != tc.wantNumber || got.Size != tc.wantSize {
				t.Errorf("Normalize() = %+v, se esperaba number=%d size=%d", got, tc.wantNumber, tc.wantSize)
			}
			if tc.in.Offset() != tc.wantOffset {
				t.Errorf("Offset() = %d, se esperaba %d", tc.in.Offset(), tc.wantOffset)
			}
			if tc.in.Limit() != tc.wantLimit {
				t.Errorf("Limit() = %d, se esperaba %d", tc.in.Limit(), tc.wantLimit)
			}
		})
	}
}
