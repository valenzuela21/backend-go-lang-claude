package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"backend/internal/platform/config"
)

// writeEnv crea un archivo .env temporal con el contenido indicado.
func writeEnv(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("escribiendo .env: %v", err)
	}
	return path
}

func TestLoadValoresPorDefecto(t *testing.T) {
	// Sin t.Parallel: Load escribe variables de entorno del proceso.
	cfg, err := config.Load(filepath.Join(t.TempDir(), "no-existe.env"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.HTTP.Port != "8080" {
		t.Errorf("puerto = %q, se esperaba 8080", cfg.HTTP.Port)
	}
	if cfg.App.Env != "development" {
		t.Errorf("env = %q, se esperaba development", cfg.App.Env)
	}
	if cfg.DB.Configured() {
		t.Error("sin DATABASE_URL, DB.Configured() deberia ser false")
	}
	// Fuera de produccion se rellena un secreto de desarrollo para poder arrancar.
	if cfg.JWT.Secret == "" {
		t.Error("se esperaba un secreto de desarrollo por defecto")
	}
}

func TestLoadArchivoEnv(t *testing.T) {
	path := writeEnv(t, strings.Join([]string{
		"# comentario",
		"",
		"HTTP_PORT=9999",
		"export JWT_TTL=30m",
		`DATABASE_URL="postgres://user:pass@localhost:5432/fleet?sslmode=disable"`,
		"CORS_ALLOWED_ORIGINS=https://a.com, https://b.com",
		"DB_MAX_CONNS=25",
	}, "\n"))

	t.Setenv("HTTP_PORT", "")
	t.Setenv("JWT_TTL", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	t.Setenv("DB_MAX_CONNS", "")
	os.Unsetenv("HTTP_PORT")
	os.Unsetenv("JWT_TTL")
	os.Unsetenv("DATABASE_URL")
	os.Unsetenv("CORS_ALLOWED_ORIGINS")
	os.Unsetenv("DB_MAX_CONNS")

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.HTTP.Port != "9999" {
		t.Errorf("puerto = %q, se esperaba 9999", cfg.HTTP.Port)
	}
	if cfg.JWT.TTL != 30*time.Minute {
		t.Errorf("TTL = %v, se esperaba 30m (prefijo export ignorado)", cfg.JWT.TTL)
	}
	if !strings.HasPrefix(cfg.DB.URL, "postgres://") {
		t.Errorf("DATABASE_URL = %q, se esperaban comillas eliminadas", cfg.DB.URL)
	}
	if len(cfg.CORS.AllowedOrigins) != 2 || cfg.CORS.AllowedOrigins[1] != "https://b.com" {
		t.Errorf("origenes = %v, se esperaban 2 sin espacios", cfg.CORS.AllowedOrigins)
	}
	if cfg.DB.MaxConns != 25 {
		t.Errorf("MaxConns = %d, se esperaba 25", cfg.DB.MaxConns)
	}
}

func TestLoadEntornoTienePrioridadSobreArchivo(t *testing.T) {
	path := writeEnv(t, "HTTP_PORT=1111\n")
	t.Setenv("HTTP_PORT", "2222")

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTP.Port != "2222" {
		t.Errorf("puerto = %q, la variable de entorno debe ganar al archivo", cfg.HTTP.Port)
	}
}

func TestLoadArchivoMalFormado(t *testing.T) {
	path := writeEnv(t, "ESTO_NO_TIENE_IGUAL\n")

	if _, err := config.Load(path); err == nil {
		t.Fatal("se esperaba un error por linea mal formada")
	}
}

func TestLoadProduccionExigeSecretos(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{
			name: "sin JWT_SECRET",
			env: map[string]string{
				"APP_ENV": "production", "JWT_SECRET": "",
				"DATABASE_URL": "postgres://localhost/fleet", "CORS_ALLOWED_ORIGINS": "https://a.com",
			},
			wantErr: "JWT_SECRET",
		},
		{
			name: "JWT_SECRET corto",
			env: map[string]string{
				"APP_ENV": "production", "JWT_SECRET": "corto",
				"DATABASE_URL": "postgres://localhost/fleet", "CORS_ALLOWED_ORIGINS": "https://a.com",
			},
			wantErr: "JWT_SECRET",
		},
		{
			name: "sin DATABASE_URL",
			env: map[string]string{
				"APP_ENV": "production", "JWT_SECRET": strings.Repeat("x", 40),
				"DATABASE_URL": "", "CORS_ALLOWED_ORIGINS": "https://a.com",
			},
			wantErr: "DATABASE_URL",
		},
		{
			name: "CORS abierto",
			env: map[string]string{
				"APP_ENV": "production", "JWT_SECRET": strings.Repeat("x", 40),
				"DATABASE_URL": "postgres://localhost/fleet", "CORS_ALLOWED_ORIGINS": "*",
			},
			wantErr: "CORS_ALLOWED_ORIGINS",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
				if v == "" {
					os.Unsetenv(k)
				}
			}

			_, err := config.Load(filepath.Join(t.TempDir(), "no-existe.env"))
			if err == nil {
				t.Fatalf("se esperaba un error que mencionara %s", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error = %v, deberia mencionar %s", err, tc.wantErr)
			}
		})
	}
}

func TestLoadProduccionValida(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", strings.Repeat("x", 40))
	t.Setenv("DATABASE_URL", "postgres://localhost/fleet")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://portal.example.com")

	cfg, err := config.Load(filepath.Join(t.TempDir(), "no-existe.env"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.App.IsProduction() {
		t.Error("IsProduction() deberia ser true")
	}
	if cfg.HTTP.Addr() != ":8080" {
		t.Errorf("Addr() = %q, se esperaba :8080", cfg.HTTP.Addr())
	}
}

func TestLoadCORSPorDefecto(t *testing.T) {
	// Sin t.Parallel: Load escribe variables de entorno del proceso.
	unset(t, "CORS_ALLOW_CREDENTIALS", "CORS_ALLOW_PRIVATE_NETWORK")

	cfg, err := config.Load(filepath.Join(t.TempDir(), "no-existe.env"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.CORS.AllowCredentials {
		t.Error("AllowCredentials deberia ser false por defecto")
	}
	// En desarrollo el frontend suele consumir la api por la IP de la LAN.
	if !cfg.CORS.AllowPrivateNetwork {
		t.Error("AllowPrivateNetwork deberia ser true fuera de produccion")
	}
}

func TestLoadCORSRedPrivadaSegunEntorno(t *testing.T) {
	cases := []struct {
		name     string
		appEnv   string
		override string
		want     bool
	}{
		{name: "desarrollo por defecto", appEnv: "development", want: true},
		{name: "produccion por defecto", appEnv: "production", want: false},
		{name: "desarrollo desactivado", appEnv: "development", override: "false", want: false},
		{name: "produccion activado", appEnv: "production", override: "true", want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.appEnv)
			// Valores validos para que produccion supere la validacion.
			t.Setenv("JWT_SECRET", strings.Repeat("x", 40))
			t.Setenv("DATABASE_URL", "postgres://localhost/fleet")
			t.Setenv("CORS_ALLOWED_ORIGINS", "https://portal.example.com")

			if tc.override == "" {
				unset(t, "CORS_ALLOW_PRIVATE_NETWORK")
			} else {
				t.Setenv("CORS_ALLOW_PRIVATE_NETWORK", tc.override)
			}

			cfg, err := config.Load(filepath.Join(t.TempDir(), "no-existe.env"))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if cfg.CORS.AllowPrivateNetwork != tc.want {
				t.Errorf("AllowPrivateNetwork = %v, se esperaba %v", cfg.CORS.AllowPrivateNetwork, tc.want)
			}
		})
	}
}

func TestLoadCORSCredenciales(t *testing.T) {
	t.Setenv("CORS_ALLOW_CREDENTIALS", "true")

	cfg, err := config.Load(filepath.Join(t.TempDir(), "no-existe.env"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.CORS.AllowCredentials {
		t.Error("AllowCredentials deberia ser true")
	}
}

// unset limpia variables de entorno y las restaura al terminar la prueba.
func unset(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
}
