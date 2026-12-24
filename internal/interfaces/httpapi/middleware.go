package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"backend/internal/domain"
	"backend/internal/infrastructure/security"
)

// Claves de context. Se usan tipos privados para evitar colisiones.
type (
	requestIDKey struct{}
	identityKey  struct{}
)

// Middleware es una funcion que envuelve un handler.
type Middleware func(http.Handler) http.Handler

// chain aplica los middleware en orden: el primero es el mas externo.
func chain(h http.Handler, mw ...Middleware) http.Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		h = mw[i](h)
	}
	return h
}

// RequestIDFromContext devuelve el identificador de la peticion en curso.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// IdentityFromContext devuelve la identidad autenticada.
func IdentityFromContext(ctx context.Context) (domain.Identity, bool) {
	identity, ok := ctx.Value(identityKey{}).(domain.Identity)
	return identity, ok
}

// withRequestID asigna un identificador unico a cada peticion y lo propaga
// en el context y en la cabecera de respuesta.
func withRequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := strings.TrimSpace(r.Header.Get("X-Request-Id"))
			if id == "" || len(id) > 64 {
				id = uuid.NewString()
			}
			w.Header().Set("X-Request-Id", id)
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id)))
		})
	}
}

// statusRecorder captura el codigo de estado para el log de acceso.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(b)
	s.bytes += n
	return n, err
}

// withLogging registra un log de acceso por peticion.
func withLogging(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}

			next.ServeHTTP(rec, r)

			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			logger.Info("http",
				slog.String("request_id", RequestIDFromContext(r.Context())),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Int("bytes", rec.bytes),
				slog.Duration("duration", time.Since(start)))
		})
	}
}

// withRecover evita que un panic derribe el servidor.
func withRecover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recuperado",
						slog.String("request_id", RequestIDFromContext(r.Context())),
						slog.String("path", r.URL.Path),
						slog.Any("panic", rec),
						slog.String("stack", string(debug.Stack())))

					writeJSON(w, http.StatusInternalServerError, errorBody{Error: errorDetail{
						Code:      "internal_error",
						Message:   "error interno del servidor",
						RequestID: RequestIDFromContext(r.Context()),
					}})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// Cabeceras que el navegador puede leer desde JavaScript. Sin esto el
// frontend no puede correlacionar un error con el log del servidor.
const corsExposedHeaders = "X-Request-Id"

const (
	corsAllowedMethods = "GET, POST, PATCH, DELETE, OPTIONS"
	corsAllowedHeaders = "Authorization, Content-Type, X-Request-Id"
	corsMaxAge         = "600"
)

// corsPolicy describe la politica de intercambio de recursos entre origenes.
type corsPolicy struct {
	// AllowedOrigins acepta "*" como comodin total. La coincidencia es exacta:
	// http://localhost:5173 y http://192.168.1.10:5173 son origenes distintos.
	AllowedOrigins []string
	// AllowCredentials habilita el envio de cookies. La especificacion prohibe
	// combinarlo con "*", asi que en ese caso se refleja el origen recibido.
	AllowCredentials bool
	// AllowPrivateNetwork responde el preflight de Private Network Access, que
	// Chrome exige cuando una pagina publica llama a una IP privada.
	AllowPrivateNetwork bool
}

// withCORS aplica la politica de origenes permitidos.
//
// Las cabeceras se escriben antes de delegar en el siguiente handler para que
// tambien viajen en las respuestas de error: si faltan, el navegador oculta el
// motivo real del fallo detras de un error generico de CORS.
func withCORS(p corsPolicy) Middleware {
	allowAll := slices.Contains(p.AllowedOrigins, "*")
	// Con credenciales no se puede responder "*": hay que reflejar el origen.
	echoOrigin := !allowAll || p.AllowCredentials

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			if origin != "" {
				// La respuesta depende del origen, incluso para negarla.
				w.Header().Add("Vary", "Origin")

				if allowAll || slices.Contains(p.AllowedOrigins, origin) {
					if echoOrigin {
						w.Header().Set("Access-Control-Allow-Origin", origin)
					} else {
						w.Header().Set("Access-Control-Allow-Origin", "*")
					}
					if p.AllowCredentials {
						w.Header().Set("Access-Control-Allow-Credentials", "true")
					}
					w.Header().Set("Access-Control-Expose-Headers", corsExposedHeaders)
					w.Header().Set("Access-Control-Allow-Methods", corsAllowedMethods)
					w.Header().Set("Access-Control-Allow-Headers", corsAllowedHeaders)
					w.Header().Set("Access-Control-Max-Age", corsMaxAge)

					if p.AllowPrivateNetwork && r.Header.Get("Access-Control-Request-Private-Network") == "true" {
						w.Header().Set("Access-Control-Allow-Private-Network", "true")
					}
				}
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// withBodyLimit acota el tamanio del cuerpo aceptado.
func withBodyLimit(maxBytes int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// withSecurityHeaders aplica cabeceras defensivas basicas.
func withSecurityHeaders() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Referrer-Policy", "no-referrer")
			next.ServeHTTP(w, r)
		})
	}
}

// errorPageWriter sustituye las paginas de error en texto plano que genera
// net/http (404 y 405) por el mismo JSON que usa el resto de la API,
// sin alterar el codigo de estado.
type errorPageWriter struct {
	http.ResponseWriter
	requestID string
	discard   bool
}

func (w *errorPageWriter) WriteHeader(code int) {
	// Si el Content-Type ya es JSON, la respuesta viene de un handler propio.
	isJSON := strings.HasPrefix(w.Header().Get("Content-Type"), "application/json")
	if (code == http.StatusNotFound || code == http.StatusMethodNotAllowed) && !isJSON {
		message := "la ruta solicitada no existe"
		errCode := "not_found"
		if code == http.StatusMethodNotAllowed {
			message = "metodo no permitido para esta ruta"
			errCode = "method_not_allowed"
		}

		body, err := json.Marshal(errorBody{Error: errorDetail{
			Code:      errCode,
			Message:   message,
			RequestID: w.requestID,
		}})
		if err != nil {
			w.ResponseWriter.WriteHeader(code)
			return
		}

		w.discard = true
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.ResponseWriter.WriteHeader(code)
		_, _ = w.ResponseWriter.Write(body)
		return
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *errorPageWriter) Write(b []byte) (int, error) {
	if w.discard {
		// Descarta el cuerpo original ("404 page not found").
		return len(b), nil
	}
	return w.ResponseWriter.Write(b)
}

// withJSONErrorPages aplica errorPageWriter a toda la peticion.
func withJSONErrorPages() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(&errorPageWriter{
				ResponseWriter: w,
				requestID:      RequestIDFromContext(r.Context()),
			}, r)
		})
	}
}

// tokenParser abstrae la validacion del token de acceso.
type tokenParser interface {
	Parse(token string) (*security.Claims, error)
}

// requireAuth valida el token Bearer y deja la identidad en el context.
func requireAuth(tokens tokenParser, logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			scheme, token, found := strings.Cut(header, " ")
			if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				writeError(w, r, logger, fmt.Errorf("%w: falta la cabecera Authorization: Bearer <token>", domain.ErrUnauthorized))
				return
			}

			claims, err := tokens.Parse(strings.TrimSpace(token))
			if err != nil {
				writeError(w, r, logger, err)
				return
			}

			identity := domain.Identity{
				UserID:    claims.UserID,
				CompanyID: claims.CompanyID,
				Role:      claims.Role,
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, identity)))
		})
	}
}
