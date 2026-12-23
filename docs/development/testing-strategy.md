# Testing Strategy

## 1. Objetivo

Garantizar la calidad, estabilidad y confiabilidad del backend.

## 2. Tipos de pruebas

### Unit Tests
Probar funciones, servicios y reglas de negocio de forma aislada.

### Integration Tests
Validar la interacción con:

- PostgreSQL.
- TimescaleDB.
- Kafka.
- APIs externas.

### API Tests
Validar:

- Endpoints.
- Códigos HTTP.
- Validaciones.
- Autenticación.
- Autorización.
- Respuestas JSON.

### Performance Tests
Evaluar:

- Volumen de solicitudes.
- Latencia.
- Escrituras de telemetría.
- Consultas temporales.
- Concurrencia.

## 3. Convenciones

- Nombrar archivos con _test.go.
- Utilizar testing de Go.
- Utilizar tablas de casos de prueba cuando corresponda.
- Cubrir casos exitosos y errores.
- Evitar depender del orden de ejecución.

## 4. Comandos

```bash
go test ./...
go test -race ./...
go test -cover ./...
go vet ./...
```

## 5. Integración continua

Las pruebas deben ejecutarse automáticamente antes de integrar cambios a la rama principal.

## 6. Criterios de aceptación

Una funcionalidad no se considera terminada si:

- No compila.
- Tiene pruebas fallidas.
- Presenta errores críticos.
- No contempla escenarios de error.
- No cumple los requisitos establecidos.