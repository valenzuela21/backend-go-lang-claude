package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/internal/application"
	"backend/internal/domain"
	"backend/internal/infrastructure/security"
	"backend/internal/interfaces/httpapi"
	"backend/internal/testsupport"
)

type apiFixture struct {
	handler  http.Handler
	vehicles *testsupport.VehicleRepo
	health   *testsupport.HealthChecker
}

// newAPIFixture construye la api con repositorios en memoria. Los opts
// permiten ajustar las dependencias antes de construir el servidor.
func newAPIFixture(t *testing.T, opts ...func(*httpapi.Deps)) *apiFixture {
	t.Helper()

	companies := testsupport.NewCompanyRepo()
	users := testsupport.NewUserRepo()
	vehicles := testsupport.NewVehicleRepo()
	health := &testsupport.HealthChecker{}

	hasher := security.NewBcryptHasher(4)
	tokens := security.NewJWTIssuer("secreto-de-pruebas-con-mas-de-32-caracteres", "test", time.Hour)

	deps := httpapi.Deps{
		// io.Discard evita ensuciar la salida de las pruebas.
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Auth:        application.NewAuthService(companies, users, testsupport.NewTxManager(), hasher, tokens),
		Companies:   application.NewCompanyService(companies),
		Vehicles:    application.NewVehicleService(vehicles),
		Health:      health,
		Tokens:      tokens,
		PingTimeout: time.Second,
		MaxBodyByte: 1 << 20,
	}
	for _, opt := range opts {
		opt(&deps)
	}

	server := httpapi.NewServer(deps)

	return &apiFixture{handler: server.Handler(), vehicles: vehicles, health: health}
}

// do ejecuta una peticion contra el handler y devuelve la respuesta.
func (f *apiFixture) do(t *testing.T, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("serializando cuerpo: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

// registerAndLogin crea una empresa con su admin y devuelve un token valido.
func (f *apiFixture) registerAndLogin(t *testing.T) string {
	t.Helper()

	rec := f.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"company_name":  "Transportes Demo",
		"tax_id":        "900123456",
		"company_email": "contacto@demo.com",
		"admin_name":    "Ada Lovelace",
		"admin_email":   "ada@demo.com",
		"password":      "clave-segura-123",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register: status = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}

	rec = f.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email":    "ada@demo.com",
		"password": "clave-segura-123",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("login: status = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}

	var payload struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decodificando login: %v", err)
	}
	if payload.Data.Token == "" {
		t.Fatal("no se recibio token")
	}
	return payload.Data.Token
}

func TestHealthEndpoints(t *testing.T) {
	t.Parallel()

	t.Run("liveness responde 200 sin tocar la base de datos", func(t *testing.T) {
		t.Parallel()
		f := newAPIFixture(t)
		f.health.Err = domain.ErrStorageUnavailable // aun asi debe responder 200

		rec := f.do(t, http.MethodGet, "/health", "", nil)
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, se esperaba 200", rec.Code)
		}
	})

	t.Run("readiness responde 200 con base de datos disponible", func(t *testing.T) {
		t.Parallel()
		f := newAPIFixture(t)

		rec := f.do(t, http.MethodGet, "/health/ready", "", nil)
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, se esperaba 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), `"database":"up"`) {
			t.Errorf("cuerpo inesperado: %s", rec.Body.String())
		}
	})

	t.Run("readiness responde 503 con pista si no hay base de datos", func(t *testing.T) {
		t.Parallel()
		f := newAPIFixture(t)
		f.health.Err = domain.ErrStorageUnavailable

		rec := f.do(t, http.MethodGet, "/health/ready", "", nil)
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("status = %d, se esperaba 503", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "DATABASE_URL") {
			t.Errorf("la respuesta deberia incluir una pista accionable: %s", rec.Body.String())
		}
	})
}

func TestAutenticacionRequerida(t *testing.T) {
	t.Parallel()

	rutas := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/vehicles"},
		{http.MethodPost, "/api/v1/vehicles"},
		{http.MethodGet, "/api/v1/companies"},
		{http.MethodGet, "/api/v1/auth/me"},
	}

	for _, ruta := range rutas {
		t.Run(ruta.method+" "+ruta.path, func(t *testing.T) {
			t.Parallel()
			f := newAPIFixture(t)

			rec := f.do(t, ruta.method, ruta.path, "", nil)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, se esperaba 401", rec.Code)
			}
		})
	}
}

func TestTokensInvalidos(t *testing.T) {
	t.Parallel()

	f := newAPIFixture(t)
	valido := f.registerAndLogin(t)

	cases := []struct {
		name  string
		token string
	}{
		{"basura", "esto-no-es-un-jwt"},
		{"firma alterada", valido[:len(valido)-4] + "AAAA"},
		{"vacio", " "},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := f.do(t, http.MethodGet, "/api/v1/auth/me", tc.token, nil)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, se esperaba 401", rec.Code)
			}
		})
	}
}

func TestCicloDeVidaDeVehiculo(t *testing.T) {
	t.Parallel()

	f := newAPIFixture(t)
	token := f.registerAndLogin(t)

	// Alta
	rec := f.do(t, http.MethodPost, "/api/v1/vehicles", token, map[string]any{
		"plate": "abc-123", "brand": "Volvo", "year": 2022,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("alta: status = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}

	var created struct {
		Data domain.Vehicle `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodificando alta: %v", err)
	}
	if created.Data.Plate != "ABC123" {
		t.Errorf("placa = %q, se esperaba normalizada a ABC123", created.Data.Plate)
	}

	id := created.Data.ID.String()

	// Consulta
	if rec := f.do(t, http.MethodGet, "/api/v1/vehicles/"+id, token, nil); rec.Code != http.StatusOK {
		t.Errorf("consulta: status = %d, se esperaba 200", rec.Code)
	}

	// Modificacion
	rec = f.do(t, http.MethodPatch, "/api/v1/vehicles/"+id, token, map[string]string{"status": "maintenance"})
	if rec.Code != http.StatusOK {
		t.Fatalf("modificacion: status = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}

	// Listado con metadatos de paginacion
	rec = f.do(t, http.MethodGet, "/api/v1/vehicles?page=1&page_size=10", token, nil)
	var list struct {
		Data []domain.Vehicle `json:"data"`
		Meta struct {
			Total      int `json:"total"`
			TotalPages int `json:"total_pages"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decodificando listado: %v", err)
	}
	if list.Meta.Total != 1 || len(list.Data) != 1 {
		t.Errorf("listado = %d items, total = %d; se esperaba 1 y 1", len(list.Data), list.Meta.Total)
	}

	// Baja
	if rec := f.do(t, http.MethodDelete, "/api/v1/vehicles/"+id, token, nil); rec.Code != http.StatusNoContent {
		t.Errorf("baja: status = %d, se esperaba 204", rec.Code)
	}
	if rec := f.do(t, http.MethodGet, "/api/v1/vehicles/"+id, token, nil); rec.Code != http.StatusNotFound {
		t.Errorf("tras la baja: status = %d, se esperaba 404", rec.Code)
	}
}

func TestErroresDeEntrada(t *testing.T) {
	t.Parallel()

	f := newAPIFixture(t)
	token := f.registerAndLogin(t)

	t.Run("validacion devuelve 400 con los campos", func(t *testing.T) {
		rec := f.do(t, http.MethodPost, "/api/v1/vehicles", token, map[string]any{"plate": "AB", "year": 1700})
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, se esperaba 400", rec.Code)
		}

		var payload struct {
			Error struct {
				Code   string              `json:"code"`
				Fields []domain.FieldError `json:"fields"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decodificando error: %v", err)
		}
		if payload.Error.Code != "invalid_input" {
			t.Errorf("code = %q, se esperaba invalid_input", payload.Error.Code)
		}
		if len(payload.Error.Fields) < 2 {
			t.Errorf("se esperaban al menos 2 campos con error, se obtuvo %v", payload.Error.Fields)
		}
	})

	t.Run("campo desconocido devuelve 400", func(t *testing.T) {
		rec := f.do(t, http.MethodPost, "/api/v1/vehicles", token, map[string]any{"plate": "ABC123", "color": "rojo"})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, se esperaba 400", rec.Code)
		}
	})

	t.Run("uuid invalido en la ruta devuelve 400", func(t *testing.T) {
		rec := f.do(t, http.MethodGet, "/api/v1/vehicles/no-es-uuid", token, nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, se esperaba 400", rec.Code)
		}
	})

	t.Run("cuerpo vacio devuelve 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/vehicles", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		f.handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, se esperaba 400", rec.Code)
		}
	})
}

func TestErroresDeAlmacenamientoSeTraducenA503(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		err      error
		wantCode string
		wantHint string
	}{
		{"sin conexion", domain.ErrStorageUnavailable, "storage_unavailable", "DATABASE_URL"},
		{"sin tablas", domain.ErrSchemaNotInitialized, "schema_not_initialized", "schema.sql"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newAPIFixture(t)
			token := f.registerAndLogin(t)

			// El fallo se inyecta despues de autenticar, para aislar el efecto.
			f.vehicles.FailWith = tc.err

			rec := f.do(t, http.MethodGet, "/api/v1/vehicles", token, nil)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, se esperaba 503; cuerpo = %s", rec.Code, rec.Body.String())
			}

			var payload struct {
				Error struct {
					Code string `json:"code"`
					Hint string `json:"hint"`
				} `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatalf("decodificando error: %v", err)
			}
			if payload.Error.Code != tc.wantCode {
				t.Errorf("code = %q, se esperaba %q", payload.Error.Code, tc.wantCode)
			}
			if !strings.Contains(payload.Error.Hint, tc.wantHint) {
				t.Errorf("hint = %q, deberia mencionar %q", payload.Error.Hint, tc.wantHint)
			}
		})
	}
}

func TestRutasYCabeceras(t *testing.T) {
	t.Parallel()

	f := newAPIFixture(t)
	token := f.registerAndLogin(t)

	t.Run("ruta inexistente responde JSON", func(t *testing.T) {
		rec := f.do(t, http.MethodGet, "/api/v1/noexiste", token, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, se esperaba 404", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("Content-Type = %q, se esperaba JSON", ct)
		}
	})

	t.Run("metodo no permitido", func(t *testing.T) {
		rec := f.do(t, http.MethodDelete, "/api/v1/companies", token, nil)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, se esperaba 405", rec.Code)
		}
	})

	t.Run("cabeceras de seguridad y request id", func(t *testing.T) {
		rec := f.do(t, http.MethodGet, "/health", "", nil)
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("X-Content-Type-Options = %q", got)
		}
		if rec.Header().Get("X-Request-Id") == "" {
			t.Error("falta la cabecera X-Request-Id")
		}
	})

	t.Run("preflight CORS", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/vehicles", nil)
		req.Header.Set("Origin", "https://portal.example.com")
		req.Header.Set("Access-Control-Request-Method", "GET")
		rec := httptest.NewRecorder()
		f.handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Errorf("status = %d, se esperaba 204", rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") == "" {
			t.Error("falta Access-Control-Allow-Origin")
		}
		if got := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "PATCH") {
			t.Errorf("Access-Control-Allow-Methods = %q", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Authorization") {
			t.Errorf("Access-Control-Allow-Headers = %q", got)
		}
	})
}

func TestAislamientoMultiempresaHTTP(t *testing.T) {
	t.Parallel()

	f := newAPIFixture(t)
	tokenA := f.registerAndLogin(t)

	// Alta de un vehiculo en la empresa A.
	rec := f.do(t, http.MethodPost, "/api/v1/vehicles", tokenA, map[string]any{"plate": "ABC123"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("alta: status = %d", rec.Code)
	}
	var created struct {
		Data domain.Vehicle `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodificando alta: %v", err)
	}

	// Segunda empresa.
	rec = f.do(t, http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"company_name": "Otra Empresa", "tax_id": "800999999",
		"company_email": "x@otra.com", "admin_name": "Bob",
		"admin_email": "bob@otra.com", "password": "clave-segura-456",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("register B: status = %d, cuerpo = %s", rec.Code, rec.Body.String())
	}
	rec = f.do(t, http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"email": "bob@otra.com", "password": "clave-segura-456",
	})
	var login struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &login); err != nil {
		t.Fatalf("decodificando login B: %v", err)
	}
	tokenB := login.Data.Token

	t.Run("no accede al vehiculo ajeno", func(t *testing.T) {
		rec := f.do(t, http.MethodGet, "/api/v1/vehicles/"+created.Data.ID.String(), tokenB, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, se esperaba 404", rec.Code)
		}
	})

	t.Run("no accede a la empresa ajena", func(t *testing.T) {
		rec := f.do(t, http.MethodGet, "/api/v1/companies/"+created.Data.CompanyID.String(), tokenB, nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, se esperaba 404", rec.Code)
		}
	})

	t.Run("no puede crear empresas sin ser platform_admin", func(t *testing.T) {
		rec := f.do(t, http.MethodPost, "/api/v1/companies", tokenB, map[string]string{
			"name": "Intrusa", "tax_id": "1", "email": "i@i.com",
		})
		if rec.Code != http.StatusForbidden {
			t.Errorf("status = %d, se esperaba 403", rec.Code)
		}
	})

	t.Run("solo ve su propia empresa en el listado", func(t *testing.T) {
		rec := f.do(t, http.MethodGet, "/api/v1/companies", tokenB, nil)
		var list struct {
			Data []domain.Company `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
			t.Fatalf("decodificando listado: %v", err)
		}
		if len(list.Data) != 1 || list.Data[0].TaxID != "800999999" {
			t.Errorf("listado inesperado: %+v", list.Data)
		}
	})
}
