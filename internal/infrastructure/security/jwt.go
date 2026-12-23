package security

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"backend/internal/domain"
)

// Claims son los datos de identidad que viajan en el token.
// company_id es la base del aislamiento multiempresa: nunca se acepta
// desde el cuerpo o la query de la peticion.
type Claims struct {
	UserID    uuid.UUID
	CompanyID uuid.UUID
	Role      domain.Role
}

// tokenClaims es la representacion serializada de Claims.
type tokenClaims struct {
	CompanyID string `json:"company_id"`
	Role      string `json:"role"`
	jwt.RegisteredClaims
}

// JWTIssuer emite y valida tokens HS256.
type JWTIssuer struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

// NewJWTIssuer construye el emisor de tokens.
func NewJWTIssuer(secret, issuer string, ttl time.Duration) *JWTIssuer {
	return &JWTIssuer{secret: []byte(secret), issuer: issuer, ttl: ttl}
}

// TTL expone la vigencia configurada de los tokens.
func (j *JWTIssuer) TTL() time.Duration {
	return j.ttl
}

// Issue genera un token firmado para el usuario indicado.
func (j *JWTIssuer) Issue(u *domain.User) (string, time.Time, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(j.ttl)

	claims := tokenClaims{
		CompanyID: u.CompanyID.String(),
		Role:      string(u.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID.String(),
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        uuid.NewString(),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("firmando token: %w", err)
	}
	return signed, expiresAt, nil
}

// Parse valida la firma, el emisor y la vigencia del token.
// Cualquier fallo se traduce a domain.ErrUnauthorized.
func (j *JWTIssuer) Parse(token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &tokenClaims{},
		func(t *jwt.Token) (any, error) {
			// Se fija el algoritmo esperado para evitar alg=none y confusion de claves.
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("algoritmo de firma inesperado: %v", t.Header["alg"])
			}
			return j.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(j.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: token invalido", domain.ErrUnauthorized)
	}

	claims, ok := parsed.Claims.(*tokenClaims)
	if !ok || !parsed.Valid {
		return nil, fmt.Errorf("%w: token invalido", domain.ErrUnauthorized)
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, fmt.Errorf("%w: subject invalido", domain.ErrUnauthorized)
	}
	companyID, err := uuid.Parse(claims.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("%w: company_id invalido", domain.ErrUnauthorized)
	}
	role := domain.Role(claims.Role)
	if !role.Valid() {
		return nil, fmt.Errorf("%w: rol invalido", domain.ErrUnauthorized)
	}

	return &Claims{UserID: userID, CompanyID: companyID, Role: role}, nil
}
