# AGENTS.md — Fleet Monitoring Platform (backend)

## Que es este repo

API REST en Go para monitoreo de flotas. Arquitectura por capas (dominio →
aplicacion → infraestructura → interfaces). Fase 1 y parte de la 2-3 del
roadmap del README estan implementadas: fundamentos, autenticacion JWT,
empresas y vehiculos.

- `go.mod`: module `backend`, go 1.27.5. Los imports internos son `backend/internal/...`.
- Dependencias directas (solo 4, deliberadamente): `pgx/v5`, `golang-jwt/jwt/v5`,
  `golang.org/x/crypto` (bcrypt), `google/uuid`. **Sin framework web ni ORM**:
  routing con `net/http` y SQL escrito a mano con consultas parametrizadas.
- `CLAUDE.md` fue eliminado en el commit `9505250`; este archivo lo reemplaza.

## La API arranca sin base de datos (a proposito)

Es el punto mas importante y el menos obvio del disenio:

- El pool de `pgxpool` es **perezoso** (`MinConns=0`): no conecta hasta la primera consulta.
- Si `DATABASE_URL` esta vacio, `postgres.New` devuelve un `DB` con pool `nil`
  que responde `domain.ErrStorageUnavailable` en lugar de provocar un panic.
- `GET /health` responde 200 siempre; `GET /health/ready` hace ping real y
  devuelve 503 con una pista accionable.
- `translateError` en `internal/infrastructure/postgres/db.go` traduce SQLSTATE a
  errores de dominio. Distingue **"no hay conexion"** (503 `storage_unavailable`)
  de **"las tablas no existen"** (SQLSTATE 42P01 → 503 `schema_not_initialized`,
  con la pista de importar `schema.sql`). No romper esa distincion: es lo que
  hace diagnosticable el arranque en limpio.

## Comandos

No hay Makefile ni task runner. Todo es Go estandar desde la raiz:

```bash
go run ./cmd/api                 # levanta la API (lee .env si existe)
go run ./cmd/api -env=/dev/null  # ignora .env y usa solo variables de entorno

gofmt -w . && go vet ./... && go test ./...   # orden esperado antes de entregar
go test -race ./...
go test ./internal/application -run TestAuthLogin -v   # un solo test
```

Base de datos:

```bash
psql "$DATABASE_URL" -f schema.sql   # crea todo el esquema; es idempotente
```

`schema.sql` no duplica el DDL: incluye `migrations/*.sql` con `\ir`, asi que
**el esquema se edita solo en `migrations/`**. `\ir` resuelve rutas respecto al
archivo, por lo que puede ejecutarse desde cualquier directorio.

`golangci-lint` figura como "a evaluar" en `coding-standards.md` §7: no esta configurado.

## Estructura real

```
cmd/api/main.go                       composition root y apagado ordenado
internal/domain/                      entidades, reglas, errores centinela e interfaces de repositorio
internal/application/                 casos de uso (AuthService, CompanyService, VehicleService)
internal/infrastructure/postgres/     repositorios SQL + traduccion de errores + transacciones
internal/infrastructure/security/     bcrypt y emision/validacion de JWT
internal/interfaces/httpapi/          rutas, middleware, DTOs, handlers, mapeo de errores a HTTP
internal/platform/{config,logger}/    carga de .env sin dependencias y slog
internal/testsupport/                 repositorios en memoria SOLO para pruebas
migrations/                           DDL versionado (fuente de verdad del esquema)
schema.sql                            importador que incluye las migraciones en orden
```

Convenciones que no se deducen de los nombres:

- Las **interfaces de repositorio viven en `domain`** y las implementa
  `infrastructure` (las dependencias apuntan al dominio). `PasswordHasher` y
  `TokenIssuer`, en cambio, se declaran en `application`, donde se consumen.
- Las transacciones se propagan **por `context`**: `DB.WithinTx` guarda la `pgx.Tx`
  en el context y `DB.querier(ctx)` la recupera. Un repositorio dentro de
  `WithinTx` usa la transaccion automaticamente, sin cambiar su firma.
- Los listados obtienen el total con `count(*) OVER()` en la misma consulta,
  no con un `SELECT count(*)` aparte.
- `writeError` en `httpapi/response.go` es **el unico lugar** donde se decide el
  codigo de estado HTTP. Los handlers solo propagan el error del dominio.
- `withJSONErrorPages` reescribe como JSON los 404/405 que genera `net/http`.
  Por eso **no hay un catch-all `"/"`**: registrarlo haria que `ServeMux` dejara
  de distinguir ruta inexistente (404) de metodo incorrecto (405).

## Aislamiento multiempresa

Es la regla de negocio critica (`docs/requeriments/business-rules.md` §1) y esta
aplicada en tres niveles; no debilitar ninguno:

1. `company_id` sale **siempre del JWT**, nunca del cuerpo ni de la query.
   `VehicleService.List` sobrescribe `filter.CompanyID` con el del actor.
2. Los metodos del repositorio de vehiculos reciben `companyID` y lo incluyen en
   el `WHERE`, incluso en las busquedas por id.
3. Acceder a datos de otra empresa devuelve **404, no 403**, para no revelar su
   existencia. Solo `platform_admin` cruza fronteras de empresa.

## Base de datos

- `migrations/0001_init.sql`: nucleo transaccional (13 tablas) con roles y
  permisos semilla. `migrations/0002_telemetry_timescale.sql`: telemetria.
- Verificado contra **PostgreSQL 18.6**: se ejecuta limpio y es idempotente.
- `0002` funciona con y sin TimescaleDB: un bloque `DO` convierte
  `vehicle_telemetry` en hypertable solo si la extension esta instalada.
- Claves foraneas **compuestas** `(company_id, id)` entre entidades de negocio:
  impiden a nivel de base de datos que una asignacion mezcle empresas. Por eso
  varias tablas tienen un `UNIQUE (company_id, id)` aparentemente redundante.
- `ON DELETE SET NULL` no se puede usar en la FK compuesta de `vehicles.fleet_id`
  porque anularia tambien `company_id`, que es `NOT NULL`; se usa `RESTRICT`.
- En el trigger `set_updated_at` se usa `now()` a secas. `now() AT TIME ZONE 'utc'`
  devuelve un timestamp **sin** zona y se reinterpretaria al asignarlo a `TIMESTAMPTZ`.
- La placa se normaliza en el dominio (mayusculas, sin espacios ni guiones) y un
  `CHECK` lo reafirma en la tabla. Unicidad de placa por empresa, no global.
- No hay usuarios semilla: crear el primero via `POST /api/v1/auth/register` y,
  si hace falta, promoverlo con `UPDATE users SET role = 'platform_admin'`.

## Pruebas

- Todas las pruebas corren **sin base de datos**, con los repositorios en memoria
  de `internal/testsupport`. `go test ./...` pasa en un clon limpio.
- Usar `security.NewBcryptHasher(4)` en pruebas; el coste por defecto las vuelve lentas.
- **Hueco conocido**: `internal/infrastructure/postgres` no tiene pruebas (0%).
  El SQL se valido manualmente contra un cluster temporal. Unas pruebas de
  integracion contra PostgreSQL real siguen pendientes.

## Secretos

`.env` estuvo versionado y ya se saco del indice (`git rm --cached`); `.gitignore`
lo excluye. No volver a versionarlo y documentar variables nuevas solo en
`.env.example`. Fuera de produccion, `JWT_SECRET` vacio se rellena con un valor
de desarrollo; en produccion la configuracion falla si falta, si mide menos de
32 caracteres, si no hay `DATABASE_URL` o si `CORS_ALLOWED_ORIGINS` es `*`.

## Rutas de documentacion reales (ojo)

El README (§3.1) apunta a rutas que **no existen**. Las reales son
`docs/arquitecture/` (no "architecture") y `docs/requeriments/` (no
"requirements"); tampoco existe `docs/README.md`. No renombrar las carpetas ni
"corregir" el README sin que se pida.

`system-arquitecture.md` menciona .NET, Apache Druid y frontends React: describe
el sistema completo, no este repo, cuyo alcance es solo el backend Go.

## Pendiente (fases siguientes del README)

Flotas, conductores y dispositivos GPS como endpoints (sus tablas ya existen);
ingesta de telemetria, ultima ubicacion e historial de recorridos; alertas y
reportes; Kafka, Docker y AWS.

## Flujo de trabajo (README §9 y §14)

Desarrollo incremental, con plan previo y aprobacion antes de cambios
arquitectonicos. Al cerrar cada tarea informar: archivos creados y modificados,
funcionalidades, dependencias, pruebas ejecutadas y su resultado, pendientes y
decisiones tecnicas. Una funcionalidad no esta terminada si no compila, tiene
pruebas fallidas o no cubre escenarios de error.
