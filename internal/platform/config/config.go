// Package config carga la configuracion desde variables de entorno y, de forma
// opcional, desde un archivo .env. No se usa ninguna dependencia externa.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config agrupa toda la configuracion del servicio.
type Config struct {
	App  App
	HTTP HTTP
	DB   DB
	JWT  JWT
	CORS CORS
}

// App contiene parametros generales de ejecucion.
type App struct {
	Env      string
	LogLevel string
}

// IsProduction indica si el servicio corre en un entorno productivo.
func (a App) IsProduction() bool {
	return a.Env == "production" || a.Env == "prod"
}

// HTTP contiene los parametros del servidor HTTP.
type HTTP struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	MaxBodyBytes    int64
}

// Addr devuelve la direccion de escucha del servidor.
func (h HTTP) Addr() string {
	return ":" + h.Port
}

// DB contiene la configuracion de acceso a PostgreSQL/TimescaleDB.
type DB struct {
	URL         string
	MaxConns    int32
	MinConns    int32
	PingTimeout time.Duration
}

// Configured indica si hay cadena de conexion definida.
func (d DB) Configured() bool {
	return strings.TrimSpace(d.URL) != ""
}

// JWT contiene la configuracion de emision de tokens.
type JWT struct {
	Secret string
	Issuer string
	TTL    time.Duration
}

// CORS contiene la politica de origenes permitidos.
//
// La coincidencia de origenes es exacta, sin comodines parciales: un frontend
// de desarrollo abierto desde otro equipo de la red es un origen distinto al
// de localhost y debe listarse aparte
// (por ejemplo http://localhost:5173,http://192.168.1.10:5173).
type CORS struct {
	AllowedOrigins []string
	// AllowCredentials habilita cookies entre origenes. Requiere una lista
	// explicita de origenes: la especificacion prohibe credenciales con "*".
	AllowCredentials bool
	// AllowPrivateNetwork responde el preflight de Private Network Access que
	// Chrome exige al llamar a una IP privada desde una pagina publica. Por
	// defecto solo se habilita fuera de produccion.
	AllowPrivateNetwork bool
}

// Load lee el archivo .env (si existe) y construye la configuracion.
// Las variables ya presentes en el entorno tienen prioridad sobre el archivo.
func Load(envFile string) (*Config, error) {
	if err := loadEnvFile(envFile); err != nil {
		return nil, fmt.Errorf("cargando %s: %w", envFile, err)
	}

	cfg := &Config{
		App: App{
			Env:      getString("APP_ENV", "development"),
			LogLevel: getString("LOG_LEVEL", "info"),
		},
		HTTP: HTTP{
			Port:            getString("HTTP_PORT", "8080"),
			ReadTimeout:     getDuration("HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    getDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			ShutdownTimeout: getDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
			MaxBodyBytes:    int64(getInt("HTTP_MAX_BODY_BYTES", 1<<20)),
		},
		DB: DB{
			URL:         getString("DATABASE_URL", ""),
			MaxConns:    int32(getInt("DB_MAX_CONNS", 10)),
			MinConns:    int32(getInt("DB_MIN_CONNS", 0)),
			PingTimeout: getDuration("DB_PING_TIMEOUT", 2*time.Second),
		},
		JWT: JWT{
			Secret: getString("JWT_SECRET", ""),
			Issuer: getString("JWT_ISSUER", "fleet-monitoring-api"),
			TTL:    getDuration("JWT_TTL", 24*time.Hour),
		},
		CORS: CORS{
			AllowedOrigins:   getList("CORS_ALLOWED_ORIGINS", []string{"*"}),
			AllowCredentials: getBool("CORS_ALLOW_CREDENTIALS", false),
		},
	}

	// El preflight de red privada se habilita por defecto solo fuera de
	// produccion, donde el frontend suele consumir la api por la IP de la LAN.
	cfg.CORS.AllowPrivateNetwork = getBool("CORS_ALLOW_PRIVATE_NETWORK", !cfg.App.IsProduction())

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// devSecret se usa solo fuera de produccion cuando JWT_SECRET esta vacio,
// para que el servicio arranque en local sin configuracion previa.
const devSecret = "dev-only-insecure-secret-change-me-32+"

func (c *Config) validate() error {
	var problems []string

	if c.HTTP.Port == "" {
		problems = append(problems, "HTTP_PORT no puede estar vacio")
	}
	if c.JWT.TTL <= 0 {
		problems = append(problems, "JWT_TTL debe ser mayor que cero")
	}
	if c.HTTP.MaxBodyBytes <= 0 {
		problems = append(problems, "HTTP_MAX_BODY_BYTES debe ser mayor que cero")
	}

	if c.App.IsProduction() {
		// En produccion los secretos son obligatorios y no hay valores por defecto.
		if len(c.JWT.Secret) < 32 {
			problems = append(problems, "JWT_SECRET es obligatorio en produccion y debe tener al menos 32 caracteres")
		}
		if !c.DB.Configured() {
			problems = append(problems, "DATABASE_URL es obligatorio en produccion")
		}
		for _, o := range c.CORS.AllowedOrigins {
			if o == "*" {
				problems = append(problems, "CORS_ALLOWED_ORIGINS no puede ser '*' en produccion")
				break
			}
		}
	} else if c.JWT.Secret == "" {
		c.JWT.Secret = devSecret
	}

	if len(problems) > 0 {
		return errors.New("configuracion invalida: " + strings.Join(problems, "; "))
	}
	return nil
}

// loadEnvFile parsea un archivo con formato KEY=VALUE. Ignora lineas vacias y
// comentarios. No sobrescribe variables ya definidas en el entorno.
func loadEnvFile(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil // el archivo .env es opcional
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		raw = strings.TrimPrefix(raw, "export ")
		key, value, found := strings.Cut(raw, "=")
		if !found {
			return fmt.Errorf("linea %d: se esperaba KEY=VALUE", line)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("linea %d: clave vacia", line)
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, unquote(strings.TrimSpace(value))); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func unquote(v string) string {
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}

func getString(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			return b
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(strings.TrimSpace(v)); err == nil {
			return d
		}
	}
	return fallback
}

func getList(key string, fallback []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}
