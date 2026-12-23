package domain_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"backend/internal/domain"
)

func TestNormalizePlate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"minusculas", "abc123", "ABC123"},
		{"con guion", "ABC-123", "ABC123"},
		{"con espacios", " abc 123 ", "ABC123"},
		{"mixto", " ab-c 12 3", "ABC123"},
		{"vacio", "   ", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := domain.NormalizePlate(tc.input); got != tc.want {
				t.Errorf("NormalizePlate(%q) = %q, se esperaba %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNewVehicle(t *testing.T) {
	t.Parallel()

	companyID := uuid.New()

	cases := []struct {
		name       string
		companyID  uuid.UUID
		plate      string
		year       int
		vin        string
		wantErr    bool
		wantFields []string
	}{
		{name: "valido", companyID: companyID, plate: "ABC123", year: 2020},
		{name: "valido sin anio ni vin", companyID: companyID, plate: "XYZ789"},
		{
			name: "sin empresa", companyID: uuid.Nil, plate: "ABC123",
			wantErr: true, wantFields: []string{"company_id"},
		},
		{
			name: "placa corta", companyID: companyID, plate: "AB",
			wantErr: true, wantFields: []string{"plate"},
		},
		{
			name: "placa vacia", companyID: companyID, plate: "",
			wantErr: true, wantFields: []string{"plate"},
		},
		{
			name: "anio antiguo", companyID: companyID, plate: "ABC123", year: 1800,
			wantErr: true, wantFields: []string{"year"},
		},
		{
			name: "vin corto", companyID: companyID, plate: "ABC123", vin: "SHORT",
			wantErr: true, wantFields: []string{"vin"},
		},
		{
			name: "varios errores", companyID: uuid.Nil, plate: "A", year: 1000,
			wantErr: true, wantFields: []string{"company_id", "plate", "year"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v, err := domain.NewVehicle(tc.companyID, nil, tc.plate, "Volvo", "FH16", tc.vin, tc.year)

			if !tc.wantErr {
				if err != nil {
					t.Fatalf("no se esperaba error, se obtuvo: %v", err)
				}
				if v.Status != domain.VehicleStatusActive {
					t.Errorf("estado inicial = %q, se esperaba active", v.Status)
				}
				if v.Plate != domain.NormalizePlate(tc.plate) {
					t.Errorf("placa = %q, se esperaba normalizada", v.Plate)
				}
				return
			}

			if err == nil {
				t.Fatal("se esperaba un error de validacion")
			}
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("errors.Is(err, ErrInvalidInput) = false, err = %v", err)
			}

			var validation domain.ValidationErrors
			if !errors.As(err, &validation) {
				t.Fatalf("se esperaba ValidationErrors, se obtuvo %T", err)
			}
			for _, field := range tc.wantFields {
				if !hasField(validation, field) {
					t.Errorf("falta el error del campo %q en %v", field, validation)
				}
			}
		})
	}
}

func TestVehicleApply(t *testing.T) {
	t.Parallel()

	v, err := domain.NewVehicle(uuid.New(), nil, "ABC123", "Volvo", "FH16", "", 2020)
	if err != nil {
		t.Fatalf("preparando vehiculo: %v", err)
	}
	original := v.UpdatedAt

	t.Run("actualiza y normaliza", func(t *testing.T) {
		plate := "xyz-789"
		status := domain.VehicleStatusMaintenance
		if err := v.Apply(domain.VehicleUpdate{Plate: &plate, Status: &status}); err != nil {
			t.Fatalf("Apply: %v", err)
		}
		if v.Plate != "XYZ789" {
			t.Errorf("placa = %q, se esperaba XYZ789", v.Plate)
		}
		if v.Status != domain.VehicleStatusMaintenance {
			t.Errorf("estado = %q, se esperaba maintenance", v.Status)
		}
		if !v.UpdatedAt.After(original) {
			t.Error("updated_at no avanzo")
		}
	})

	t.Run("rechaza estado invalido", func(t *testing.T) {
		bad := domain.VehicleStatus("volando")
		if err := v.Apply(domain.VehicleUpdate{Status: &bad}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("se esperaba ErrInvalidInput, se obtuvo %v", err)
		}
	})
}

func TestVehicleStatusValid(t *testing.T) {
	t.Parallel()

	valid := []domain.VehicleStatus{"active", "inactive", "maintenance"}
	for _, s := range valid {
		if !s.Valid() {
			t.Errorf("%q deberia ser valido", s)
		}
	}
	for _, s := range []domain.VehicleStatus{"", "ACTIVE", "borrado"} {
		if s.Valid() {
			t.Errorf("%q no deberia ser valido", s)
		}
	}
}

func hasField(errs domain.ValidationErrors, field string) bool {
	for _, fe := range errs {
		if fe.Field == field {
			return true
		}
	}
	return false
}
