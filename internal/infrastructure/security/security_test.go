package security_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"backend/internal/domain"
	"backend/internal/infrastructure/security"
)

// Coste minimo de bcrypt: las pruebas no deben pagar el coste de produccion.
const testCost = 4

func TestBcryptHasher(t *testing.T) {
	t.Parallel()

	hasher := security.NewBcryptHasher(testCost)
	const password = "clave-segura-123"

	hash, err := hasher.Hash(password)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if hash == password {
		t.Fatal("el hash no puede ser igual a la contrasena")
	}

	if err := hasher.Compare(hash, password); err != nil {
		t.Errorf("Compare con la contrasena correcta: %v", err)
	}

	err = hasher.Compare(hash, "incorrecta")
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Errorf("se esperaba ErrUnauthorized, se obtuvo %v", err)
	}

	// Dos hashes de la misma contrasena deben diferir (salt aleatorio).
	otro, err := hasher.Hash(password)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if hash == otro {
		t.Error("dos hashes de la misma contrasena no deberian coincidir")
	}
}

func newUser() *domain.User {
	return &domain.User{
		ID:        uuid.New(),
		CompanyID: uuid.New(),
		Role:      domain.RoleCompanyAdmin,
	}
}

func TestJWTIssueYParse(t *testing.T) {
	t.Parallel()

	issuer := security.NewJWTIssuer(strings.Repeat("s", 40), "fleet-test", time.Hour)
	user := newUser()

	token, expiresAt, err := issuer.Issue(user)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if !expiresAt.After(time.Now().UTC()) {
		t.Error("el token nace expirado")
	}

	claims, err := issuer.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != user.ID {
		t.Errorf("UserID = %v, se esperaba %v", claims.UserID, user.ID)
	}
	if claims.CompanyID != user.CompanyID {
		t.Errorf("CompanyID = %v, se esperaba %v", claims.CompanyID, user.CompanyID)
	}
	if claims.Role != user.Role {
		t.Errorf("Role = %v, se esperaba %v", claims.Role, user.Role)
	}
}

func TestJWTRechazaTokensInvalidos(t *testing.T) {
	t.Parallel()

	issuer := security.NewJWTIssuer(strings.Repeat("s", 40), "fleet-test", time.Hour)
	valido, _, err := issuer.Issue(newUser())
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	t.Run("firma alterada", func(t *testing.T) {
		t.Parallel()
		if _, err := issuer.Parse(valido[:len(valido)-4] + "AAAA"); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("se esperaba ErrUnauthorized, se obtuvo %v", err)
		}
	})

	t.Run("otra clave de firma", func(t *testing.T) {
		t.Parallel()
		otro := security.NewJWTIssuer(strings.Repeat("z", 40), "fleet-test", time.Hour)
		if _, err := otro.Parse(valido); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("se esperaba ErrUnauthorized, se obtuvo %v", err)
		}
	})

	t.Run("otro emisor", func(t *testing.T) {
		t.Parallel()
		otro := security.NewJWTIssuer(strings.Repeat("s", 40), "otro-emisor", time.Hour)
		if _, err := otro.Parse(valido); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("se esperaba ErrUnauthorized, se obtuvo %v", err)
		}
	})

	t.Run("token expirado", func(t *testing.T) {
		t.Parallel()
		expirado := security.NewJWTIssuer(strings.Repeat("s", 40), "fleet-test", -time.Hour)
		token, _, err := expirado.Issue(newUser())
		if err != nil {
			t.Fatalf("Issue: %v", err)
		}
		if _, err := expirado.Parse(token); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("se esperaba ErrUnauthorized, se obtuvo %v", err)
		}
	})

	t.Run("basura", func(t *testing.T) {
		t.Parallel()
		for _, raw := range []string{"", "abc", "a.b.c", "Bearer x"} {
			if _, err := issuer.Parse(raw); !errors.Is(err, domain.ErrUnauthorized) {
				t.Errorf("Parse(%q) deberia fallar con ErrUnauthorized, se obtuvo %v", raw, err)
			}
		}
	})

	t.Run("algoritmo none", func(t *testing.T) {
		t.Parallel()
		// Cabecera {"alg":"none","typ":"JWT"} con payload arbitrario y sin firma.
		const alfNone = "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0." +
			"eyJzdWIiOiIwMTIzNDU2Ny04OWFiLWNkZWYtMDEyMy00NTY3ODlhYmNkZWYifQ."
		if _, err := issuer.Parse(alfNone); !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("alg=none debe rechazarse, se obtuvo %v", err)
		}
	})
}
