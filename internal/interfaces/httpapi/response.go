// Package httpapi expone la API REST: rutas, middleware, DTOs y handlers.
// No contiene logica de negocio: traduce HTTP a casos de uso y viceversa.
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"backend/internal/application"
	"backend/internal/domain"
)

// envelope es la forma de toda respuesta exitosa.
type envelope struct {
	Data any   `json:"data"`
	Meta *meta `json:"meta,omitempty"`
}

// meta describe la paginacion de un listado.
type meta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// errorBody es la forma de toda respuesta de error.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code      string              `json:"code"`
	Message   string              `json:"message"`
	Hint      string              `json:"hint,omitempty"`
	Fields    []domain.FieldError `json:"fields,omitempty"`
	RequestID string              `json:"request_id,omitempty"`
}

// writeJSON serializa una respuesta con el codigo indicado.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// La cabecera ya fue enviada: solo queda registrarlo.
		slog.Error("no se pudo escribir la respuesta JSON", slog.Any("error", err))
	}
}

// writeData responde con un recurso.
func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, envelope{Data: data})
}

// writeList responde con un listado paginado.
func writeList[T any](w http.ResponseWriter, result *application.ListResult[T]) {
	page := result.Page.Normalize()
	totalPages := 0
	if page.Size > 0 {
		totalPages = (result.Total + page.Size - 1) / page.Size
	}
	items := result.Items
	if items == nil {
		items = []T{}
	}
	writeJSON(w, http.StatusOK, envelope{
		Data: items,
		Meta: &meta{
			Page:       page.Number,
			PageSize:   page.Size,
			Total:      result.Total,
			TotalPages: totalPages,
		},
	})
}

// Pistas accionables para el escenario inicial del proyecto: la API funciona
// antes de que exista la base de datos, y el cliente debe saber que falta.
const (
	hintStorageUnavailable = "la API esta activa pero no puede conectarse a PostgreSQL. Verifica DATABASE_URL en .env y que el servidor este levantado."
	hintSchemaMissing      = "las tablas no existen todavia. Importa el esquema con: psql \"$DATABASE_URL\" -f schema.sql"
)

// writeError traduce un error del dominio a una respuesta HTTP.
// Es el unico lugar donde se decide el codigo de estado.
func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	detail := errorDetail{RequestID: RequestIDFromContext(r.Context())}
	status := http.StatusInternalServerError

	var validation domain.ValidationErrors

	switch {
	case errors.As(err, &validation):
		status = http.StatusBadRequest
		detail.Code = "invalid_input"
		detail.Message = "los datos enviados no son validos"
		detail.Fields = validation.Fields()

	case errors.Is(err, domain.ErrInvalidInput):
		status = http.StatusBadRequest
		detail.Code = "invalid_input"
		detail.Message = err.Error()

	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		detail.Code = "unauthorized"
		detail.Message = "credenciales invalidas"

	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		detail.Code = "forbidden"
		detail.Message = err.Error()

	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		detail.Code = "not_found"
		detail.Message = "recurso no encontrado"

	case errors.Is(err, domain.ErrAlreadyExists):
		status = http.StatusConflict
		detail.Code = "conflict"
		detail.Message = err.Error()

	case errors.Is(err, domain.ErrSchemaNotInitialized):
		status = http.StatusServiceUnavailable
		detail.Code = "schema_not_initialized"
		detail.Message = "el esquema de base de datos no esta inicializado"
		detail.Hint = hintSchemaMissing

	case errors.Is(err, domain.ErrStorageUnavailable):
		status = http.StatusServiceUnavailable
		detail.Code = "storage_unavailable"
		detail.Message = "base de datos no disponible"
		detail.Hint = hintStorageUnavailable

	default:
		detail.Code = "internal_error"
		// Nunca se filtra el error interno al cliente.
		detail.Message = "error interno del servidor"
	}

	if status >= http.StatusInternalServerError {
		logger.Error("fallo al procesar la peticion",
			slog.String("request_id", detail.RequestID),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Any("error", err))
	} else {
		logger.Debug("peticion rechazada",
			slog.String("request_id", detail.RequestID),
			slog.Int("status", status),
			slog.String("code", detail.Code),
			slog.Any("error", err))
	}

	writeJSON(w, status, errorBody{Error: detail})
}

// decodeJSON lee y valida el cuerpo JSON de la peticion.
// Rechaza campos desconocidos y cuerpos con mas de un documento.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" &&
		ct != "application/json" && ct != "application/json; charset=utf-8" {
		return fmt.Errorf("%w: Content-Type debe ser application/json", domain.ErrInvalidInput)
	}

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxBytes *http.MaxBytesError
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError

		switch {
		case errors.As(err, &maxBytes):
			return fmt.Errorf("%w: el cuerpo excede %d bytes", domain.ErrInvalidInput, maxBytes.Limit)
		case errors.Is(err, io.EOF):
			return fmt.Errorf("%w: el cuerpo esta vacio", domain.ErrInvalidInput)
		case errors.As(err, &syntaxErr):
			return fmt.Errorf("%w: JSON mal formado en la posicion %d", domain.ErrInvalidInput, syntaxErr.Offset)
		case errors.As(err, &typeErr):
			return fmt.Errorf("%w: el campo %q tiene un tipo incorrecto", domain.ErrInvalidInput, typeErr.Field)
		default:
			return fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
		}
	}

	if dec.More() {
		return fmt.Errorf("%w: se esperaba un unico objeto JSON", domain.ErrInvalidInput)
	}
	return nil
}
