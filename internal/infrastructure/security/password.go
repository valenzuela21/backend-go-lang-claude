// Package security implementa los mecanismos de hashing de contrasenas y
// emision/validacion de tokens JWT.
package security

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"backend/internal/domain"
)

// BcryptHasher implementa el hashing de contrasenas con bcrypt.
type BcryptHasher struct {
	cost int
}

// NewBcryptHasher construye el hasher. Un cost de 0 usa el valor por defecto
// de la libreria (10).
func NewBcryptHasher(cost int) *BcryptHasher {
	if cost <= 0 {
		cost = bcrypt.DefaultCost
	}
	return &BcryptHasher{cost: cost}
}

// Hash genera el hash de una contrasena en claro.
func (h *BcryptHasher) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		return "", fmt.Errorf("generando hash de contrasena: %w", err)
	}
	return string(hash), nil
}

// Compare verifica una contrasena contra su hash.
// Devuelve domain.ErrUnauthorized cuando no coincide, para no filtrar detalles.
func (h *BcryptHasher) Compare(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return domain.ErrUnauthorized
		}
		return fmt.Errorf("verificando contrasena: %w", err)
	}
	return nil
}
