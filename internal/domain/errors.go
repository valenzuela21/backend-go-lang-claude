package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Errores centinela del dominio. La capa HTTP los traduce a codigos de estado.
var (
	// ErrNotFound indica que la entidad solicitada no existe.
	ErrNotFound = errors.New("recurso no encontrado")
	// ErrAlreadyExists indica una violacion de unicidad de negocio.
	ErrAlreadyExists = errors.New("el recurso ya existe")
	// ErrInvalidInput indica datos de entrada que no cumplen las reglas de negocio.
	ErrInvalidInput = errors.New("datos de entrada invalidos")
	// ErrUnauthorized indica credenciales ausentes o invalidas.
	ErrUnauthorized = errors.New("credenciales invalidas")
	// ErrForbidden indica que el usuario autenticado no puede ejecutar la operacion.
	ErrForbidden = errors.New("operacion no permitida")
	// ErrStorageUnavailable indica que la base de datos no esta accesible.
	ErrStorageUnavailable = errors.New("base de datos no disponible")
	// ErrSchemaNotInitialized indica que las tablas todavia no fueron creadas.
	ErrSchemaNotInitialized = errors.New("esquema de base de datos no inicializado")
)

// FieldError describe el fallo de validacion de un campo concreto.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors agrupa los fallos de validacion de una entidad.
type ValidationErrors []FieldError

// Error implementa error.
func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return ErrInvalidInput.Error()
	}
	parts := make([]string, 0, len(v))
	for _, fe := range v {
		parts = append(parts, fmt.Sprintf("%s: %s", fe.Field, fe.Message))
	}
	return strings.Join(parts, "; ")
}

// Is permite que errors.Is(err, ErrInvalidInput) funcione con ValidationErrors.
func (v ValidationErrors) Is(target error) bool {
	return target == ErrInvalidInput
}

// Fields expone los errores de campo para serializarlos en la respuesta.
func (v ValidationErrors) Fields() []FieldError {
	return []FieldError(v)
}

// add agrega un error de campo al conjunto.
func (v *ValidationErrors) add(field, message string) {
	*v = append(*v, FieldError{Field: field, Message: message})
}

// orNil devuelve nil cuando no hubo errores, para poder retornarlo directamente.
func (v ValidationErrors) orNil() error {
	if len(v) == 0 {
		return nil
	}
	return v
}
