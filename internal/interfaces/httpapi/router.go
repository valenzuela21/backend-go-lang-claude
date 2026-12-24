package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"backend/internal/application"
	"backend/internal/domain"
)

// Server agrupa las dependencias de la capa HTTP y construye el enrutador.
type Server struct {
	logger      *slog.Logger
	auth        *application.AuthService
	companies   *application.CompanyService
	vehicles    *application.VehicleService
	health      domain.HealthChecker
	tokens      tokenParser
	pingTimeout time.Duration
	maxBody     int64
	cors        corsPolicy
}

// Deps son las dependencias necesarias para construir el servidor HTTP.
type Deps struct {
	Logger      *slog.Logger
	Auth        *application.AuthService
	Companies   *application.CompanyService
	Vehicles    *application.VehicleService
	Health      domain.HealthChecker
	Tokens      tokenParser
	PingTimeout time.Duration
	MaxBodyByte int64
	CORSOrigins []string
	// CORSAllowCredentials habilita cookies entre origenes.
	CORSAllowCredentials bool
	// CORSAllowPrivateNetwork responde el preflight de Private Network Access.
	CORSAllowPrivateNetwork bool
}

// NewServer construye el servidor HTTP con valores por defecto razonables.
func NewServer(d Deps) *Server {
	if d.PingTimeout <= 0 {
		d.PingTimeout = 2 * time.Second
	}
	if d.MaxBodyByte <= 0 {
		d.MaxBodyByte = 1 << 20
	}
	if len(d.CORSOrigins) == 0 {
		d.CORSOrigins = []string{"*"}
	}
	return &Server{
		logger:      d.Logger,
		auth:        d.Auth,
		companies:   d.Companies,
		vehicles:    d.Vehicles,
		health:      d.Health,
		tokens:      d.Tokens,
		pingTimeout: d.PingTimeout,
		maxBody:     d.MaxBodyByte,
		cors: corsPolicy{
			AllowedOrigins:      d.CORSOrigins,
			AllowCredentials:    d.CORSAllowCredentials,
			AllowPrivateNetwork: d.CORSAllowPrivateNetwork,
		},
	}
}

// Handler construye el arbol de rutas con su cadena de middleware.
//
// Las rutas protegidas se registran en un mux propio montado bajo /api/v1/.
// net/http resuelve por especificidad, asi que los patrones concretos de
// /api/v1/auth/... tienen prioridad sobre el montaje generico.
func (s *Server) Handler() http.Handler {
	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/v1/auth/me", s.handleMe)

	protected.HandleFunc("GET /api/v1/companies", s.handleListCompanies)
	protected.HandleFunc("POST /api/v1/companies", s.handleCreateCompany)
	protected.HandleFunc("GET /api/v1/companies/{id}", s.handleGetCompany)
	protected.HandleFunc("PATCH /api/v1/companies/{id}", s.handleUpdateCompany)

	protected.HandleFunc("GET /api/v1/vehicles", s.handleListVehicles)
	protected.HandleFunc("POST /api/v1/vehicles", s.handleCreateVehicle)
	protected.HandleFunc("GET /api/v1/vehicles/{id}", s.handleGetVehicle)
	protected.HandleFunc("PATCH /api/v1/vehicles/{id}", s.handleUpdateVehicle)
	protected.HandleFunc("DELETE /api/v1/vehicles/{id}", s.handleDeleteVehicle)

	mux := http.NewServeMux()

	// Rutas publicas.
	mux.HandleFunc("GET /health", s.handleLiveness)
	mux.HandleFunc("GET /health/ready", s.handleReadiness)
	mux.HandleFunc("POST /api/v1/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/v1/auth/login", s.handleLogin)

	// Rutas autenticadas.
	mux.Handle("/api/v1/", requireAuth(s.tokens, s.logger)(protected))

	// No se registra un catch-all "/": eso haria que net/http dejara de
	// distinguir entre ruta inexistente (404) y metodo incorrecto (405).
	// withJSONErrorPages convierte ambas respuestas por defecto a JSON.
	return chain(mux,
		withRequestID(),
		withRecover(s.logger),
		withLogging(s.logger),
		withJSONErrorPages(),
		withSecurityHeaders(),
		withCORS(s.cors),
		withBodyLimit(s.maxBody),
	)
}

// logError normaliza el atributo de error en los logs.
func logError(err error) slog.Attr {
	return slog.Any("error", err)
}
