# PostgreSQL Standards

## 1. Propósito

PostgreSQL será el motor principal para almacenar información transaccional y relacional de la plataforma.

## 2. Entidades principales

- companies
- users
- roles
- permissions
- vehicles
- drivers
- fleets
- gps_devices
- vehicle_assignments
- alerts
- maintenance_records

Estas entidades son una propuesta inicial y deben validarse con los requisitos funcionales.

## 3. Convenciones

- Tablas en plural y snake_case.
- Columnas en snake_case.
- Primary keys con UUID cuando corresponda.
- Foreign keys explícitas.
- Fechas almacenadas en UTC.
- Utilizar TIMESTAMPTZ para fechas con zona horaria.
- Definir restricciones NOT NULL cuando sean necesarias.
- Utilizar índices para consultas frecuentes.

## 4. Consultas

- Utilizar consultas parametrizadas.
- Evitar SELECT * en consultas de producción.
- Evitar N+1.
- Implementar paginación.
- Utilizar transacciones para operaciones relacionadas.
- Analizar consultas lentas mediante EXPLAIN ANALYZE.

## 5. Migraciones

Todas las modificaciones del esquema deben realizarse mediante migraciones versionadas.

No modificar manualmente las tablas en producción.

## 6. Seguridad

- Aplicar principio de mínimo privilegio.
- Separar credenciales por entorno.
- No exponer información sensible.
- Utilizar conexiones TLS cuando corresponda.
- Evitar SQL Injection.

## 7. Rendimiento

Evaluar índices B-tree, GIN y otros según las consultas reales.

Evitar agregar índices innecesarios.