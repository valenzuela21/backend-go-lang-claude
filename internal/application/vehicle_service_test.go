package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"backend/internal/application"
	"backend/internal/domain"
	"backend/internal/testsupport"
)

func newVehicleFixture() (*application.VehicleService, *testsupport.VehicleRepo) {
	repo := testsupport.NewVehicleRepo()
	return application.NewVehicleService(repo), repo
}

func identityFor(companyID uuid.UUID, role domain.Role) domain.Identity {
	return domain.Identity{UserID: uuid.New(), CompanyID: companyID, Role: role}
}

func TestVehicleServiceCreate(t *testing.T) {
	t.Parallel()

	t.Run("asigna la empresa del actor", func(t *testing.T) {
		t.Parallel()
		svc, _ := newVehicleFixture()
		identity := identityFor(uuid.New(), domain.RoleCompanyAdmin)

		v, err := svc.Create(context.Background(), identity, application.CreateVehicleInput{Plate: "abc-123"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if v.CompanyID != identity.CompanyID {
			t.Error("el vehiculo no quedo asociado a la empresa del actor")
		}
		if v.Plate != "ABC123" {
			t.Errorf("placa = %q, se esperaba ABC123", v.Plate)
		}
	})

	t.Run("viewer no puede crear", func(t *testing.T) {
		t.Parallel()
		svc, _ := newVehicleFixture()
		identity := identityFor(uuid.New(), domain.RoleViewer)

		_, err := svc.Create(context.Background(), identity, application.CreateVehicleInput{Plate: "ABC123"})
		if !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("se esperaba ErrForbidden, se obtuvo %v", err)
		}
	})

	t.Run("placa duplicada en la misma empresa", func(t *testing.T) {
		t.Parallel()
		svc, _ := newVehicleFixture()
		identity := identityFor(uuid.New(), domain.RoleCompanyAdmin)
		ctx := context.Background()

		if _, err := svc.Create(ctx, identity, application.CreateVehicleInput{Plate: "ABC123"}); err != nil {
			t.Fatalf("primer alta: %v", err)
		}
		// Distinto formato, misma placa normalizada.
		_, err := svc.Create(ctx, identity, application.CreateVehicleInput{Plate: "abc 123"})
		if !errors.Is(err, domain.ErrAlreadyExists) {
			t.Errorf("se esperaba ErrAlreadyExists, se obtuvo %v", err)
		}
	})

	t.Run("misma placa en empresas distintas si es posible", func(t *testing.T) {
		t.Parallel()
		svc, _ := newVehicleFixture()
		ctx := context.Background()

		if _, err := svc.Create(ctx, identityFor(uuid.New(), domain.RoleCompanyAdmin),
			application.CreateVehicleInput{Plate: "ABC123"}); err != nil {
			t.Fatalf("empresa 1: %v", err)
		}
		if _, err := svc.Create(ctx, identityFor(uuid.New(), domain.RoleCompanyAdmin),
			application.CreateVehicleInput{Plate: "ABC123"}); err != nil {
			t.Errorf("empresa 2 deberia poder usar la misma placa: %v", err)
		}
	})
}

func TestVehicleServiceAislamientoMultiempresa(t *testing.T) {
	t.Parallel()

	svc, _ := newVehicleFixture()
	ctx := context.Background()

	owner := identityFor(uuid.New(), domain.RoleCompanyAdmin)
	intruder := identityFor(uuid.New(), domain.RoleCompanyAdmin)

	v, err := svc.Create(ctx, owner, application.CreateVehicleInput{Plate: "ABC123"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	t.Run("get ajeno", func(t *testing.T) {
		if _, err := svc.Get(ctx, intruder, v.ID); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("se esperaba ErrNotFound, se obtuvo %v", err)
		}
	})

	t.Run("update ajeno", func(t *testing.T) {
		brand := "Secuestrado"
		if _, err := svc.Update(ctx, intruder, v.ID, domain.VehicleUpdate{Brand: &brand}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("se esperaba ErrNotFound, se obtuvo %v", err)
		}
	})

	t.Run("delete ajeno", func(t *testing.T) {
		if err := svc.Delete(ctx, intruder, v.ID); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("se esperaba ErrNotFound, se obtuvo %v", err)
		}
	})

	t.Run("list ajeno no lo incluye", func(t *testing.T) {
		result, err := svc.List(ctx, intruder, domain.VehicleFilter{})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(result.Items) != 0 {
			t.Errorf("se obtuvieron %d vehiculos, se esperaban 0", len(result.Items))
		}
	})

	t.Run("el filtro de empresa del cliente se ignora", func(t *testing.T) {
		// Aunque el cliente intente apuntar a otra empresa, el servicio impone la suya.
		result, err := svc.List(ctx, intruder, domain.VehicleFilter{CompanyID: owner.CompanyID})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(result.Items) != 0 {
			t.Error("el company_id enviado por el cliente no debe respetarse")
		}
	})
}

func TestVehicleServiceDeleteRequiereAdmin(t *testing.T) {
	t.Parallel()

	svc, _ := newVehicleFixture()
	ctx := context.Background()
	companyID := uuid.New()

	admin := identityFor(companyID, domain.RoleCompanyAdmin)
	v, err := svc.Create(ctx, admin, application.CreateVehicleInput{Plate: "ABC123"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	operator := identityFor(companyID, domain.RoleOperator)
	if err := svc.Delete(ctx, operator, v.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("operator no deberia poder eliminar: %v", err)
	}
	if err := svc.Delete(ctx, admin, v.ID); err != nil {
		t.Errorf("company_admin deberia poder eliminar: %v", err)
	}
}

func TestVehicleServiceListPaginacion(t *testing.T) {
	t.Parallel()

	svc, _ := newVehicleFixture()
	ctx := context.Background()
	identity := identityFor(uuid.New(), domain.RoleCompanyAdmin)

	plates := []string{"AAA111", "BBB222", "CCC333", "DDD444", "EEE555"}
	for _, p := range plates {
		if _, err := svc.Create(ctx, identity, application.CreateVehicleInput{Plate: p}); err != nil {
			t.Fatalf("Create(%s): %v", p, err)
		}
	}

	result, err := svc.List(ctx, identity, domain.VehicleFilter{Page: domain.Page{Number: 2, Size: 2}})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.Total != len(plates) {
		t.Errorf("total = %d, se esperaba %d", result.Total, len(plates))
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %d, se esperaban 2", len(result.Items))
	}
	if result.Items[0].Plate != "CCC333" {
		t.Errorf("primer item = %q, se esperaba CCC333", result.Items[0].Plate)
	}
}

func TestVehicleServicePropagaErrorDeAlmacenamiento(t *testing.T) {
	t.Parallel()

	svc, repo := newVehicleFixture()
	repo.FailWith = domain.ErrSchemaNotInitialized
	identity := identityFor(uuid.New(), domain.RoleCompanyAdmin)

	_, err := svc.List(context.Background(), identity, domain.VehicleFilter{})
	if !errors.Is(err, domain.ErrSchemaNotInitialized) {
		t.Errorf("se esperaba ErrSchemaNotInitialized, se obtuvo %v", err)
	}
}
