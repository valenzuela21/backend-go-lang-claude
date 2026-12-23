package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"backend/internal/application"
	"backend/internal/domain"
	"backend/internal/infrastructure/security"
	"backend/internal/testsupport"
)

type authFixture struct {
	service   *application.AuthService
	companies *testsupport.CompanyRepo
	users     *testsupport.UserRepo
	tx        *testsupport.TxManager
}

func newAuthFixture() authFixture {
	companies := testsupport.NewCompanyRepo()
	users := testsupport.NewUserRepo()
	tx := testsupport.NewTxManager()
	// Coste minimo de bcrypt: las pruebas no deben pagar el coste de produccion.
	hasher := security.NewBcryptHasher(4)
	tokens := security.NewJWTIssuer("secreto-de-pruebas-con-mas-de-32-caracteres", "test", time.Hour)

	return authFixture{
		service:   application.NewAuthService(companies, users, tx, hasher, tokens),
		companies: companies,
		users:     users,
		tx:        tx,
	}
}

func validRegisterInput() application.RegisterInput {
	return application.RegisterInput{
		CompanyName:  "Transportes Demo",
		TaxID:        "900123456",
		CompanyEmail: "contacto@demo.com",
		AdminName:    "Ada Lovelace",
		AdminEmail:   "ada@demo.com",
		Password:     "clave-segura-123",
	}
}

func TestAuthRegister(t *testing.T) {
	t.Parallel()

	t.Run("crea empresa y administrador", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()

		result, err := f.service.Register(context.Background(), validRegisterInput())
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
		if result.User.Role != domain.RoleCompanyAdmin {
			t.Errorf("rol = %q, se esperaba company_admin", result.User.Role)
		}
		if result.User.CompanyID != result.Company.ID {
			t.Error("el usuario no quedo asociado a la empresa creada")
		}
		if result.User.PasswordHash == validRegisterInput().Password {
			t.Error("la contrasena se almaceno sin hashear")
		}
		if f.tx.Calls != 1 {
			t.Errorf("transacciones abiertas = %d, se esperaba 1", f.tx.Calls)
		}
	})

	t.Run("rechaza contrasena corta", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()

		in := validRegisterInput()
		in.Password = "corta"

		if _, err := f.service.Register(context.Background(), in); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("se esperaba ErrInvalidInput, se obtuvo %v", err)
		}
	})

	t.Run("rechaza empresa duplicada", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()

		if _, err := f.service.Register(context.Background(), validRegisterInput()); err != nil {
			t.Fatalf("primer registro: %v", err)
		}

		in := validRegisterInput()
		in.AdminEmail = "otra@demo.com"
		if _, err := f.service.Register(context.Background(), in); !errors.Is(err, domain.ErrAlreadyExists) {
			t.Errorf("se esperaba ErrAlreadyExists, se obtuvo %v", err)
		}
	})

	t.Run("propaga base de datos no disponible", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()
		f.tx.FailWith = domain.ErrStorageUnavailable

		if _, err := f.service.Register(context.Background(), validRegisterInput()); !errors.Is(err, domain.ErrStorageUnavailable) {
			t.Errorf("se esperaba ErrStorageUnavailable, se obtuvo %v", err)
		}
	})
}

func TestAuthLogin(t *testing.T) {
	t.Parallel()

	t.Run("emite token con credenciales validas", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()
		if _, err := f.service.Register(context.Background(), validRegisterInput()); err != nil {
			t.Fatalf("Register: %v", err)
		}

		result, err := f.service.Login(context.Background(), "ada@demo.com", "clave-segura-123")
		if err != nil {
			t.Fatalf("Login: %v", err)
		}
		if result.Token == "" {
			t.Error("no se emitio token")
		}
		if !result.ExpiresAt.After(time.Now().UTC()) {
			t.Error("el token ya esta expirado")
		}
	})

	t.Run("correo normalizado a minusculas", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()
		if _, err := f.service.Register(context.Background(), validRegisterInput()); err != nil {
			t.Fatalf("Register: %v", err)
		}

		if _, err := f.service.Login(context.Background(), "  ADA@DEMO.COM ", "clave-segura-123"); err != nil {
			t.Errorf("el correo deberia normalizarse: %v", err)
		}
	})

	t.Run("rechaza contrasena incorrecta", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()
		if _, err := f.service.Register(context.Background(), validRegisterInput()); err != nil {
			t.Fatalf("Register: %v", err)
		}

		if _, err := f.service.Login(context.Background(), "ada@demo.com", "incorrecta"); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("se esperaba ErrUnauthorized, se obtuvo %v", err)
		}
	})

	t.Run("usuario inexistente devuelve el mismo error", func(t *testing.T) {
		t.Parallel()
		f := newAuthFixture()

		// No debe distinguirse de una contrasena incorrecta: evita enumerar correos.
		if _, err := f.service.Login(context.Background(), "nadie@demo.com", "loquesea"); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("se esperaba ErrUnauthorized, se obtuvo %v", err)
		}
	})
}

func TestAuthMe(t *testing.T) {
	t.Parallel()
	f := newAuthFixture()

	result, err := f.service.Register(context.Background(), validRegisterInput())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	identity := domain.Identity{
		UserID:    result.User.ID,
		CompanyID: result.Company.ID,
		Role:      domain.RoleCompanyAdmin,
	}

	user, err := f.service.Me(context.Background(), identity)
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if user.Email != "ada@demo.com" {
		t.Errorf("email = %q, se esperaba ada@demo.com", user.Email)
	}
}
