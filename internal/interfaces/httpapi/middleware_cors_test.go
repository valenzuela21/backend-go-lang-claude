package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/interfaces/httpapi"
)

// corsRequest ejecuta una peticion con cabeceras de origen arbitrarias.
func corsRequest(t *testing.T, f *apiFixture, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func TestCORSComodin(t *testing.T) {
	t.Parallel()

	// Sin CORSOrigins el servidor usa "*" por defecto.
	f := newAPIFixture(t)
	const origin = "http://192.168.1.10:5173"

	t.Run("responde comodin sin credenciales", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodGet, "/health", map[string]string{"Origin": origin})

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("Access-Control-Allow-Origin = %q, se esperaba *", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Errorf("Allow-Credentials = %q, no debe emitirse junto a *", got)
		}
	})

	t.Run("expone X-Request-Id al navegador", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodGet, "/health", map[string]string{"Origin": origin})

		if got := rec.Header().Get("Access-Control-Expose-Headers"); !strings.Contains(got, "X-Request-Id") {
			t.Errorf("Access-Control-Expose-Headers = %q, se esperaba X-Request-Id", got)
		}
	})

	t.Run("declara Vary Origin", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodGet, "/health", map[string]string{"Origin": origin})

		if got := rec.Header().Values("Vary"); !strings.Contains(strings.Join(got, ","), "Origin") {
			t.Errorf("Vary = %v, se esperaba Origin", got)
		}
	})

	t.Run("sin Origin no emite cabeceras CORS", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodGet, "/health", nil)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin = %q, se esperaba vacio", got)
		}
	})

	// Las cabeceras deben viajar tambien en los errores: si faltan, el
	// navegador oculta el motivo real detras de un error generico de CORS.
	t.Run("cabeceras presentes en respuesta de error", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodGet, "/api/v1/companies", map[string]string{"Origin": origin})

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, se esperaba 401", rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") == "" {
			t.Error("falta Access-Control-Allow-Origin en el 401")
		}
	})
}

func TestCORSListaExplicita(t *testing.T) {
	t.Parallel()

	const permitido = "http://192.168.1.10:5173"
	f := newAPIFixture(t, func(d *httpapi.Deps) {
		d.CORSOrigins = []string{"http://localhost:5173", permitido}
	})

	t.Run("refleja el origen permitido", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodGet, "/health", map[string]string{"Origin": permitido})

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != permitido {
			t.Errorf("Access-Control-Allow-Origin = %q, se esperaba %q", got, permitido)
		}
	})

	// La coincidencia es exacta: mismo host y puerto, distinto esquema.
	t.Run("rechaza un origen no listado", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodGet, "/health", map[string]string{
			"Origin": "https://192.168.1.10:5173",
		})

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin = %q, se esperaba vacio", got)
		}
		// La peticion simple se sirve igual; es el navegador quien la descarta.
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, se esperaba 200", rec.Code)
		}
	})

	t.Run("preflight de origen no listado no autoriza", func(t *testing.T) {
		rec := corsRequest(t, f, http.MethodOptions, "/api/v1/vehicles", map[string]string{
			"Origin":                        "http://evil.example.com",
			"Access-Control-Request-Method": "POST",
		})

		if rec.Code != http.StatusNoContent {
			t.Errorf("status = %d, se esperaba 204", rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Errorf("Access-Control-Allow-Origin = %q, se esperaba vacio", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "" {
			t.Errorf("Access-Control-Allow-Methods = %q, se esperaba vacio", got)
		}
	})
}

func TestCORSCredenciales(t *testing.T) {
	t.Parallel()

	const origin = "http://192.168.1.10:5173"

	t.Run("lista explicita emite Allow-Credentials", func(t *testing.T) {
		f := newAPIFixture(t, func(d *httpapi.Deps) {
			d.CORSOrigins = []string{origin}
			d.CORSAllowCredentials = true
		})
		rec := corsRequest(t, f, http.MethodGet, "/health", map[string]string{"Origin": origin})

		if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Errorf("Allow-Credentials = %q, se esperaba true", got)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("Access-Control-Allow-Origin = %q, se esperaba %q", got, origin)
		}
	})

	// Con credenciales la especificacion prohibe "*": debe reflejarse el
	// origen, o el navegador descarta la respuesta.
	t.Run("con comodin refleja el origen en vez de asterisco", func(t *testing.T) {
		f := newAPIFixture(t, func(d *httpapi.Deps) {
			d.CORSOrigins = []string{"*"}
			d.CORSAllowCredentials = true
		})
		rec := corsRequest(t, f, http.MethodGet, "/health", map[string]string{"Origin": origin})

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
			t.Errorf("Access-Control-Allow-Origin = %q, se esperaba %q", got, origin)
		}
		if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Errorf("Allow-Credentials = %q, se esperaba true", got)
		}
	})
}

func TestCORSRedPrivada(t *testing.T) {
	t.Parallel()

	const origin = "https://portal.example.com"
	preflight := map[string]string{
		"Origin":                                 origin,
		"Access-Control-Request-Method":          "GET",
		"Access-Control-Request-Private-Network": "true",
	}

	t.Run("habilitado responde Allow-Private-Network", func(t *testing.T) {
		f := newAPIFixture(t, func(d *httpapi.Deps) {
			d.CORSAllowPrivateNetwork = true
		})
		rec := corsRequest(t, f, http.MethodOptions, "/api/v1/vehicles", preflight)

		if got := rec.Header().Get("Access-Control-Allow-Private-Network"); got != "true" {
			t.Errorf("Allow-Private-Network = %q, se esperaba true", got)
		}
	})

	t.Run("deshabilitado no responde Allow-Private-Network", func(t *testing.T) {
		f := newAPIFixture(t, func(d *httpapi.Deps) {
			d.CORSAllowPrivateNetwork = false
		})
		rec := corsRequest(t, f, http.MethodOptions, "/api/v1/vehicles", preflight)

		if got := rec.Header().Get("Access-Control-Allow-Private-Network"); got != "" {
			t.Errorf("Allow-Private-Network = %q, se esperaba vacio", got)
		}
	})

	// La cabecera solo se emite si el navegador la pide.
	t.Run("sin solicitud previa no se emite", func(t *testing.T) {
		f := newAPIFixture(t, func(d *httpapi.Deps) {
			d.CORSAllowPrivateNetwork = true
		})
		rec := corsRequest(t, f, http.MethodOptions, "/api/v1/vehicles", map[string]string{
			"Origin":                        origin,
			"Access-Control-Request-Method": "GET",
		})

		if got := rec.Header().Get("Access-Control-Allow-Private-Network"); got != "" {
			t.Errorf("Allow-Private-Network = %q, se esperaba vacio", got)
		}
	})
}
