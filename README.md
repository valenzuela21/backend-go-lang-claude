# Fleet Monitoring Platform

## 1. Descripción del proyecto

Tu misión es diseñar y desarrollar un MVP funcional de un API **Portal Corporativo para el Monitoreo de Flotas**, una plataforma tecnológica orientada a la administración, supervisión y monitoreo de vehículos en tiempo real.

El API REST permitirá a las empresas gestionar sus flotas, visualizar ubicaciones GPS, consultar recorridos históricos, monitorear telemetría, administrar conductores, recibir alertas y generar reportes operativos.

La solución debe diseñarse con una arquitectura moderna, modular, segura y escalable, preparada para procesar grandes volúmenes de información y permitir futuras expansiones.

El proyecto debe desarrollarse de manera incremental, priorizando primero un MVP funcional y posteriormente incorporando capacidades avanzadas.

## 2. Objetivos principales

- Centralizar la administración de flotas vehiculares.
- Monitorear vehículos en tiempo real.
- Recibir y procesar información GPS.
- Almacenar grandes volúmenes de telemetría.
- Consultar recorridos e históricos.
- Gestionar empresas, vehículos y conductores.
- Generar alertas automáticas.
- Proporcionar información para la toma de decisiones.
- Construir una arquitectura preparada para escalar.

## 3. Stack tecnológico

La plataforma utilizará las siguientes tecnologías:

| Capa | Tecnología |
|---|---|
| Backend principal | Go |
| Mensajería y eventos | Apache Kafka |
| Base de datos transaccional | PostgreSQL |
| Series temporales | TimescaleDB |
| Infraestructura | AWS |
| Contenedores | Docker |

La implementación inicial priorizará Go, PostgreSQL y TimescaleDB.

Las demás tecnologías se incorporarán según las necesidades y fases del proyecto.


### 3.1 Fuentes de referencia

Utiliza los siguientes documentos como fuente de información:

| Documento | Propósito |
|---|---|
| docs/architecture/ | Arquitectura del sistema |
| docs/database/ | Diseño y gestión de bases de datos |
| docs/development/ | Estándares de desarrollo |
| docs/references/ | Documentación técnica externa |
| docs/requirements/ | Requisitos funcionales y reglas de negocio |

Si existen contradicciones, informa antes de tomar una decisión.

### 3.2 Reglas de desarrollo

- Código limpio.
- Arquitectura mantenible.
- Seguridad.
- Escalabilidad.
- Buenas prácticas de Go.
- Pruebas automatizadas.
- Documentación técnica.
- Separación de responsabilidades.
- Manejo adecuado de errores.

## 4. Módulos principales que debe tener el api

### 4.1 Autenticación y usuarios
- Inicio de sesión.
- Gestión de usuarios.
- Roles y permisos.
- Recuperación de contraseñas.
- Control de acceso.

### 4.2 Gestión de empresas
- Registro de empresas.
- Administración de organizaciones.
- Configuración de empresas.
- Aislamiento de información por organización.

### 4.3 Gestión de flotas
- Crear y administrar flotas.
- Asociar vehículos.
- Consultar información.
- Filtrar vehículos por flota.

### 4.4 Gestión de vehículos
- Registro de vehículos.
- Edición de información.
- Asociación de dispositivos GPS.
- Estado operativo.
- Historial de asignaciones.

### 4.5 Gestión de conductores
- Registro de conductores.
- Actualización de información.
- Asociación con vehículos.
- Historial de asignaciones.

### 4.6 Monitoreo GPS
- Visualización de vehículos en mapa.
- Última ubicación conocida.
- Latitud y longitud.
- Velocidad.
- Dirección de desplazamiento.
- Estado de ignición.
- Historial de recorridos.

### 4.7 Telemetría
- Recepción de eventos GPS.
- Procesamiento de información.
- Almacenamiento temporal.
- Consulta de históricos.
- Procesamiento de grandes volúmenes de datos.

### 4.8 Alertas
- Exceso de velocidad.
- Vehículos sin comunicación.
- Entrada y salida de geocercas.
- Eventos de ignición.
- Alertas configurables.

### 4.9 Reportes
- Distancia recorrida.
- Tiempo de conducción.
- Tiempo detenido.
- Velocidad promedio.
- Historial de recorridos.
- Estadísticas por vehículo y flota.

## 5. Arquitectura general

La plataforma seguirá una arquitectura modular, separando responsabilidades entre frontend, backend, persistencia, mensajería y analítica.

### Flujo de información

1. Los dispositivos GPS generan información.
2. El backend recibe los eventos.
3. Kafka distribuye los mensajes cuando se habilite la infraestructura de eventos.
4. Los consumidores procesan la telemetría.
5. TimescaleDB almacena las series temporales.
6. PostgreSQL almacena información transaccional.
7. Apache Druid permitirá consultas analíticas avanzadas.
8. Las APIs exponen la información al frontend.
9. Los usuarios consultan y monitorean sus flotas.

## 6. Arquitectura del backend Go

El backend debe utilizar una arquitectura modular y mantenible, basada en separación de responsabilidades.

Principales capas:

- Domain.
- Application.
- Infrastructure.
- Interfaces.

Responsabilidades:

- Exponer APIs REST.
- Gestionar reglas de negocio.
- Administrar usuarios y permisos.
- Gestionar vehículos y flotas.
- Recibir información GPS.
- Procesar telemetría.
- Integrarse con bases de datos.
- Integrarse con servicios externos.

Consultar `docs/architecture/backend-architecture.md` para los detalles.

## 7. Base de datos

### PostgreSQL

Almacenará información transaccional:

- Empresas.
- Usuarios.
- Roles.
- Permisos.
- Vehículos.
- Conductores.
- Flotas.
- Dispositivos GPS.
- Configuraciones.
- Registros administrativos.

### TimescaleDB

Almacenará información temporal:

- Coordenadas GPS.
- Velocidad.
- Dirección.
- Kilometraje.
- Estado de ignición.
- Telemetría.
- Historial de ubicaciones.

Consultar `docs/architecture/database-architecture.md`.

## 8. Seguridad

La plataforma debe implementar:

- Autenticación segura.
- Autorización por roles.
- Aislamiento multiempresa.
- Validación de datos.
- Protección de APIs.
- Consultas parametrizadas.
- Gestión segura de credenciales.
- Auditoría de operaciones críticas.
- Cifrado en tránsito.

## 9. Reglas de desarrollo

- Desarrollo incremental.
- Código limpio.
- Arquitectura mantenible.
- Principios SOLID cuando corresponda.
- Buenas prácticas de Go.
- Separación de responsabilidades.
- Manejo explícito de errores.
- Pruebas automatizadas.
- Documentación técnica.
- No agregar dependencias innecesarias.

No implementar todo el proyecto en un solo paso.

Antes de modificar código, analizar el repositorio y consultar la documentación relacionada.

## 10. Fases de desarrollo

### Fase 1. Fundamentos
- Estructura del proyecto Go.
- Configuración de variables de entorno.
- Conexión PostgreSQL.
- Sistema de migraciones.
- Health checks.
- Logging.
- Manejo centralizado de errores.

### Fase 2. Autenticación y usuarios
- Registro de usuarios.
- Inicio de sesión.
- JWT.
- Roles y permisos.
- Multiempresa.

### Fase 3. Gestión de flotas
- Empresas.
- Flotas.
- Vehículos.
- Conductores.
- Dispositivos GPS.

### Fase 4. Telemetría GPS
- Modelo de telemetría.
- Integración TimescaleDB.
- Recepción de ubicaciones.
- Consulta de última ubicación.
- Historial de recorridos.

### Fase 5. Monitoreo
- APIs de monitoreo.
- Estado de vehículos.
- Consulta de posiciones.
- Visualización en tiempo real.

### Fase 6. Eventos y alertas
- Integración Kafka.
- Procesamiento de eventos.
- Alertas automáticas.
- Detección de anomalías.

### Fase 7. Reportes y optimización
- Consultas históricas.
- Estadísticas.
- Optimización de consultas.
- Pruebas de rendimiento.

### Fase 8. Infraestructura
- Docker.
- AWS.
- CI/CD.
- Observabilidad.
- Preparación para producción.

## 11. Pruebas y calidad

Cada funcionalidad debe contar con pruebas según su complejidad.

Comandos principales:

```bash
go test ./...
go test -race ./...
go test -cover ./...
go vet ./...
```

No considerar una funcionalidad terminada sin validar su funcionamiento.

## 12. Documentación

La documentación técnica se encuentra organizada en:

```text
docs/
├── architecture/
├── database/
├── development/
├── references/
└── requirements/
```

Consultar los documentos correspondientes antes de desarrollar cada funcionalidad.

## 13. Criterios de finalización del MVP

El MVP deberá permitir:

- Autenticarse en la plataforma.
- Administrar empresas y flotas.
- Registrar vehículos y conductores.
- Registrar dispositivos GPS.
- Recibir información de ubicación.
- Almacenar telemetría en TimescaleDB.
- Consultar la última ubicación de los vehículos.
- Consultar recorridos históricos.
- Visualizar vehículos en un mapa.
- Gestionar estados básicos y alertas.

## 14. Entregables por tarea

Al finalizar cada tarea, informar obligatoriamente:

1. Archivos creados.
2. Archivos modificados.
3. Funcionalidades implementadas.
4. Dependencias agregadas.
5. Pruebas ejecutadas.
6. Resultados de las pruebas.
7. Pendientes.
8. Decisiones técnicas.

## 15. Objetivo final

Construir una api corporativa de monitoreo de flotas que sirva como base para una solución empresarial, con capacidad de procesar telemetría a gran escala, administrar múltiples organizaciones y ofrecer información operativa en tiempo real.

**Prioridad principal: construir primero un MVP funcional, estable y bien documentado antes de incorporar funcionalidades avanzadas.**

## 16. Puesta en marcha

### 16.1 Requisitos

- Go 1.27.5 o superior (ver `go.mod`).
- PostgreSQL 13 o superior. TimescaleDB es opcional: el esquema funciona sin él.

### 16.2 Crear la base de datos

El esquema completo está en `schema.sql`, que incluye las migraciones de
`migrations/` en orden. Es idempotente: puede ejecutarse varias veces.

```bash
createdb fleet
psql "postgres://postgres@localhost:5432/fleet" -f schema.sql
```

Crea 13 tablas (empresas, usuarios, roles, permisos, flotas, vehículos,
conductores, dispositivos GPS, historiales de asignación, auditoría y
telemetría) junto con los roles y permisos base.

Si TimescaleDB está instalado, `vehicle_telemetry` se convierte automáticamente
en hypertable; si no, queda como tabla normal y el archivo avisa por consola.

### 16.3 Configurar y levantar la API

```bash
cp .env.example .env     # ajusta DATABASE_URL y JWT_SECRET
go run ./cmd/api
```

La API **arranca aunque la base de datos no esté disponible**. En ese caso
`GET /health` responde 200 y los endpoints de negocio devuelven 503 indicando
qué falta (configurar `DATABASE_URL` o importar `schema.sql`).

```bash
curl http://localhost:8080/health        # liveness, siempre 200
curl http://localhost:8080/health/ready  # readiness, 503 si no hay base de datos
```

### 16.4 Primer uso

```bash
# 1. Alta de empresa con su primer administrador
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"company_name":"Transportes Demo","tax_id":"900123456",
       "company_email":"contacto@demo.com","admin_name":"Ada Lovelace",
       "admin_email":"ada@demo.com","password":"clave-segura-123"}'

# 2. Inicio de sesión
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ada@demo.com","password":"clave-segura-123"}' \
  | python3 -c 'import sys,json;print(json.load(sys.stdin)["data"]["token"])')

# 3. Registrar un vehículo
curl -X POST http://localhost:8080/api/v1/vehicles \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"plate":"ABC123","brand":"Volvo","model":"FH16","year":2022}'
```

La referencia completa de rutas, campos y códigos de error está en la
sección 17.

### 16.5 Estado de los módulos

| Módulo | Estado |
|---|---|
| Fundamentos (config, logging, errores, health checks) | COMPLETED |
| Autenticación y usuarios (JWT, roles, multiempresa) | COMPLETED |
| Gestión de empresas | COMPLETED |
| Gestión de vehículos | COMPLETED |
| Gestión de flotas, conductores y dispositivos GPS | PENDING (tablas creadas, faltan endpoints) |
| Telemetría y monitoreo GPS | PENDING (tabla creada, falta ingesta y consultas) |
| Alertas y reportes | PENDING |
| Kafka, Docker, AWS y CI/CD | PENDING |

## 17. Endpoints de la API

### 17.1 Convenciones

- **Base URL**: `http://localhost:8080` (configurable con `HTTP_PORT`).
- **Prefijo de versión**: `/api/v1`. Los health checks quedan deliberadamente
  fuera del prefijo para que un balanceador los consulte sin conocer la versión.
- **Autenticación**: cabecera `Authorization: Bearer <token>`. El token se
  obtiene en `POST /api/v1/auth/login`.
- **Peticiones con cuerpo**: requieren `Content-Type: application/json`. Se
  rechazan los campos desconocidos, el cuerpo vacío, más de un objeto JSON y los
  cuerpos de más de 1 MiB.
- **`PATCH` es parcial**: solo se modifican los campos presentes; omitir un
  campo significa "no modificar".
- **`company_id` nunca se acepta** en el cuerpo ni en la query: siempre se
  deriva del token.

Toda respuesta exitosa va envuelta en `data`:

```json
{ "data": { "id": "3f8c...", "plate": "ABC123", "status": "active" } }
```

Toda respuesta de error va envuelta en `error`, con `request_id` para
correlacionar con los logs:

```json
{
  "error": {
    "code": "invalid_input",
    "message": "los datos enviados no son validos",
    "fields": [{ "field": "plate", "message": "debe tener al menos 4 caracteres" }],
    "request_id": "01HZX..."
  }
}
```

### 17.2 Paginación

| Parámetro | Por defecto | Máximo |
|---|---|---|
| `page` | 1 | — |
| `page_size` | 20 | 100 |

Los valores no numéricos se ignoran y se aplica el valor por defecto. Los
listados añaden `meta`:

```json
{ "data": [], "meta": { "page": 1, "page_size": 20, "total": 0, "total_pages": 0 } }
```

### 17.3 Roles y permisos

| Rol | Empresas | Vehículos |
|---|---|---|
| `platform_admin` | listar, crear, ver y editar todas | CRUD en cualquier empresa |
| `company_admin` | ver y editar la propia (salvo `is_active`) | CRUD completo |
| `operator` | ver la propia | crear y editar, **no** eliminar |
| `viewer` | ver la propia | solo lectura |

Acceder a un recurso de otra empresa devuelve **404, no 403**, para no revelar
su existencia.

### 17.4 Health

| Método | Ruta | Auth |
|---|---|---|
| GET | `/health` | No |
| GET | `/health/ready` | No |

`/health` responde `200` siempre y no consulta la base de datos:

```json
{ "data": { "status": "ok", "database": "not_checked" } }
```

`/health/ready` hace un ping real. Si falla responde `503` con una pista
accionable:

```json
{
  "data": {
    "status": "degraded",
    "database": "down",
    "hint": "la API esta activa pero no puede conectarse a PostgreSQL..."
  }
}
```

### 17.5 Autenticación

#### `POST /api/v1/auth/register` — No requiere token

Da de alta una empresa junto a su primer usuario administrador, en una sola
transacción. Es el único endpoint público de escritura: existe para poder
arrancar la plataforma cuando todavía no hay ningún usuario. El usuario creado
recibe el rol `company_admin`.

| Campo | Tipo | Obligatorio | Reglas |
|---|---|---|---|
| `company_name` | string | Sí | 2–150 caracteres |
| `tax_id` | string | Sí | ≤30; se normaliza a mayúsculas; único en la plataforma |
| `company_email` | string | Sí | dirección válida; se normaliza a minúsculas |
| `company_phone` | string | No | ≤30 caracteres |
| `admin_name` | string | Sí | ≤150 caracteres |
| `admin_email` | string | Sí | dirección válida; único |
| `password` | string | Sí | 8–72 caracteres (bcrypt trunca a partir de 72) |

`201` con `{"data": {"company": {...}, "user": {...}}}`. El hash de la
contraseña nunca se serializa. `409` si el `tax_id` o el email ya existen.

#### `POST /api/v1/auth/login` — No requiere token

Cuerpo: `email` y `password`, ambos obligatorios.

```json
{
  "data": {
    "token": "eyJhbGciOi...",
    "token_type": "Bearer",
    "expires_at": "2026-12-24T10:00:00Z",
    "user": {
      "id": "...",
      "company_id": "...",
      "email": "ada@demo.com",
      "full_name": "Ada Lovelace",
      "role": "company_admin",
      "is_active": true
    }
  }
}
```

`401` con credenciales inválidas, tanto si el usuario no existe como si la
contraseña es incorrecta: se compara contra un hash ficticio cuando el correo no
está registrado, para que el tiempo de respuesta no revele qué cuentas existen.
Un usuario desactivado recibe `403`.

#### `GET /api/v1/auth/me` — Requiere token

Devuelve el usuario autenticado, con la misma forma que el campo `user` del
login.

### 17.6 Empresas

| Método | Ruta | Rol mínimo |
|---|---|---|
| GET | `/api/v1/companies` | cualquiera |
| POST | `/api/v1/companies` | `platform_admin` |
| GET | `/api/v1/companies/{id}` | cualquiera (solo la propia) |
| PATCH | `/api/v1/companies/{id}` | `company_admin` |

**`GET /api/v1/companies`** — Filtros: `search` (coincidencia parcial sin
distinguir mayúsculas sobre `name` o `tax_id`), `is_active`, `page` y
`page_size`. Quien no es `platform_admin` recibe únicamente su propia empresa
(`total: 1`), con independencia de los filtros.

**`POST /api/v1/companies`** — Solo `platform_admin`; el resto recibe `403`.
Campos: `name` (2–150), `tax_id` (≤30, único), `email` (válido) y `phone`
(≤30, opcional). `201` con la empresa creada, `409` si el `tax_id` está
repetido.

**`PATCH /api/v1/companies/{id}`** — Campos opcionales `name`, `email`, `phone`
e `is_active`. Desactivar una empresa es una operación de plataforma: enviar
`is_active` sin ser `platform_admin` devuelve `403`. Un `operator` o `viewer`
recibe `403` aunque sea su propia empresa.

### 17.7 Vehículos

Todas las operaciones se resuelven dentro de la empresa del token.

| Método | Ruta | Rol mínimo |
|---|---|---|
| GET | `/api/v1/vehicles` | `viewer` |
| POST | `/api/v1/vehicles` | `operator` |
| GET | `/api/v1/vehicles/{id}` | `viewer` |
| PATCH | `/api/v1/vehicles/{id}` | `operator` |
| DELETE | `/api/v1/vehicles/{id}` | `company_admin` |

**`GET /api/v1/vehicles`** — Filtros: `status` (`active`, `inactive`,
`maintenance`), `plate` (coincidencia parcial; el valor se normaliza igual que
al dar de alta, así que `abc 123` encuentra `ABC123`), `fleet_id` (UUID), `page`
y `page_size`. Un `status` no soportado devuelve `400`; un `fleet_id` mal
formado también.

**`POST /api/v1/vehicles`**

| Campo | Tipo | Obligatorio | Reglas |
|---|---|---|---|
| `plate` | string | Sí | 4–20 caracteres; se normaliza a mayúsculas sin espacios ni guiones; única por empresa |
| `brand` | string | No | ≤60 caracteres |
| `model` | string | No | ≤60 caracteres |
| `year` | int | No | entre 1900 y el año siguiente |
| `vin` | string | No | 11–17 caracteres; se normaliza a mayúsculas |
| `fleet_id` | uuid | No | debe existir y pertenecer a la misma empresa; en caso contrario `400` |

El alta no acepta `status`: todo vehículo nace `active`. `201` con el vehículo
creado, `409` si la placa ya existe en la empresa.

**`PATCH /api/v1/vehicles/{id}`** — Acepta los mismos campos que el alta, todos
opcionales, más `status`. Las validaciones se reaplican sobre el resultado.

**`DELETE /api/v1/vehicles/{id}`** — `204` sin cuerpo. Requiere `company_admin`
o `platform_admin`; un `operator` recibe `403`.

### 17.8 Códigos de error

| `code` | HTTP | Cuándo |
|---|---|---|
| `invalid_input` | 400 | validación fallida, JSON mal formado, campo desconocido, UUID inválido. Incluye `fields` cuando el error es por campo |
| `unauthorized` | 401 | falta la cabecera `Authorization`, token inválido o expirado, credenciales incorrectas |
| `forbidden` | 403 | el rol no autoriza la operación, o el usuario está desactivado |
| `not_found` | 404 | el recurso no existe **o** pertenece a otra empresa |
| `conflict` | 409 | `tax_id`, email o placa duplicados |
| `schema_not_initialized` | 503 | las tablas no existen. `hint` indica cómo importar `schema.sql` |
| `storage_unavailable` | 503 | no hay conexión con PostgreSQL. `hint` indica revisar `DATABASE_URL` |
| `internal_error` | 500 | fallo no previsto. El detalle interno nunca se expone, solo se registra con el `request_id` |

Las rutas inexistentes devuelven `404` y los métodos no soportados `405`, ambos
en el mismo formato JSON.