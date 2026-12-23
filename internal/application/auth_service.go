// Package application contiene los casos de uso y coordina dominio e
// infraestructura. Las interfaces se declaran aqui, donde se consumen.
package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"backend/internal/domain"
)

// PasswordHasher abstrae el hashing de contrasenas.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

// TokenIssuer abstrae la emision de tokens de acceso.
type TokenIssuer interface {
	Issue(u *domain.User) (string, time.Time, error)
}

// AuthService implementa el registro inicial y el inicio de sesion.
type AuthService struct {
	companies domain.CompanyRepository
	users     domain.UserRepository
	tx        domain.TxManager
	hasher    PasswordHasher
	tokens    TokenIssuer
}

// NewAuthService construye el servicio de autenticacion.
func NewAuthService(
	companies domain.CompanyRepository,
	users domain.UserRepository,
	tx domain.TxManager,
	hasher PasswordHasher,
	tokens TokenIssuer,
) *AuthService {
	return &AuthService{companies: companies, users: users, tx: tx, hasher: hasher, tokens: tokens}
}

// RegisterInput son los datos de alta de una empresa con su primer administrador.
type RegisterInput struct {
	CompanyName  string
	TaxID        string
	CompanyEmail string
	CompanyPhone string
	AdminName    string
	AdminEmail   string
	Password     string
}

// RegisterResult devuelve la empresa y el usuario creados.
type RegisterResult struct {
	Company *domain.Company
	User    *domain.User
}

// Register da de alta una empresa junto a su usuario administrador.
// Ambas inserciones ocurren en la misma transaccion: o se crean las dos o ninguna.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*RegisterResult, error) {
	if err := domain.ValidatePasswordPolicy(in.Password); err != nil {
		return nil, err
	}

	company, err := domain.NewCompany(in.CompanyName, in.TaxID, in.CompanyEmail, in.CompanyPhone)
	if err != nil {
		return nil, err
	}

	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	user, err := domain.NewUser(company.ID, in.AdminEmail, in.AdminName, hash, domain.RoleCompanyAdmin)
	if err != nil {
		return nil, err
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.companies.Create(ctx, company); err != nil {
			if errors.Is(err, domain.ErrAlreadyExists) {
				return fmt.Errorf("%w: ya existe una empresa con ese tax_id", domain.ErrAlreadyExists)
			}
			return err
		}
		if err := s.users.Create(ctx, user); err != nil {
			if errors.Is(err, domain.ErrAlreadyExists) {
				return fmt.Errorf("%w: ya existe un usuario con ese email", domain.ErrAlreadyExists)
			}
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &RegisterResult{Company: company, User: user}, nil
}

// LoginResult contiene el token emitido y el usuario autenticado.
type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      *domain.User
}

// dummyHash se compara cuando el usuario no existe, para que el tiempo de
// respuesta no revele si un correo esta registrado.
const dummyHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

// Login valida las credenciales y emite un token de acceso.
func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Se gasta el mismo tiempo que en un usuario existente.
			_ = s.hasher.Compare(dummyHash, password)
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}

	if err := s.hasher.Compare(user.PasswordHash, password); err != nil {
		if errors.Is(err, domain.ErrUnauthorized) {
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, fmt.Errorf("%w: usuario inactivo", domain.ErrForbidden)
	}

	token, expiresAt, err := s.tokens.Issue(user)
	if err != nil {
		return nil, err
	}

	// El registro del ultimo acceso no debe impedir el login si falla.
	if err := s.users.TouchLastLogin(ctx, user.ID); err != nil {
		return &LoginResult{Token: token, ExpiresAt: expiresAt, User: user}, nil
	}

	return &LoginResult{Token: token, ExpiresAt: expiresAt, User: user}, nil
}

// Me recupera el usuario autenticado.
func (s *AuthService) Me(ctx context.Context, identity domain.Identity) (*domain.User, error) {
	user, err := s.users.GetByID(ctx, identity.UserID)
	if err != nil {
		return nil, err
	}
	if !identity.CanAccessCompany(user.CompanyID) {
		return nil, domain.ErrForbidden
	}
	return user, nil
}
