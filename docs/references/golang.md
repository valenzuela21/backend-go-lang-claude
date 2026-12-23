# Go References

## 1. Tecnología

Lenguaje principal del backend: Go.

## 2. Versión

Registrar aquí la versión de Go utilizada por el proyecto.

Fuente de verdad: go.mod.

## 3. Documentación oficial

- Go Documentation: https://go.dev/doc/
- Effective Go: https://go.dev/doc/effective_go
- Go Modules: https://go.dev/doc/modules
- Go Code Review Comments: https://go.dev/wiki/CodeReviewComments
- Go Blog: https://go.dev/blog/

## 4. Temas de referencia

- Goroutines.
- Channels.
- Context.
- Interfaces.
- Error handling.
- Generics.
- Testing.
- HTTP server.
- Database/sql.
- Concurrencia.

## 5. Reglas de uso

Priorizar documentación oficial y librerías mantenidas.

Antes de agregar paquetes, verificar compatibilidad con la versión de Go del proyecto.

## 6. Dependencias

Registrar las librerías externas aprobadas, su propósito y versión cuando corresponda.

### Dependencias directas aprobadas

| Librería | Versión | Propósito |
|---|---|---|
| `github.com/jackc/pgx/v5` | v5.13.0 | Driver de PostgreSQL y pool de conexiones (`pgxpool`). Consultas parametrizadas. |
| `github.com/golang-jwt/jwt/v5` | v5.4.0 | Emisión y validación de tokens JWT (HS256). |
| `golang.org/x/crypto` | v0.62.0 | `bcrypt` para el hashing de contraseñas. |
| `github.com/google/uuid` | v1.6.0 | Generación de identificadores UUID en el dominio. |

Decisiones deliberadas:

- **Sin framework web.** El enrutamiento usa `net/http` con los patrones de
  método y ruta disponibles desde Go 1.22 (`"GET /api/v1/vehicles/{id}"`).
- **Sin ORM.** El SQL se escribe a mano con consultas parametrizadas, según
  `docs/database/postgresql.md`.
- **Sin librería de `.env`.** El parser vive en `internal/platform/config`.
- **Sin librería de logging.** Se usa `log/slog` de la biblioteca estándar.

Antes de añadir una dependencia nueva: justificarla, verificar compatibilidad
con la versión de Go de `go.mod` y registrarla en esta tabla.