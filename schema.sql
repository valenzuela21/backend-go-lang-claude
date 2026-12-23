-- =============================================================================
-- schema.sql - Creacion completa de la base de datos
-- Fleet Monitoring Platform
--
-- USO:
--   createdb fleet                       # si la base de datos no existe
--   psql "$DATABASE_URL" -f schema.sql
--
-- o bien:
--   psql -h localhost -U postgres -d fleet -f schema.sql
--
-- Este archivo no duplica el esquema: incluye las migraciones versionadas de
-- migrations/ en orden, de modo que ambas vias produzcan exactamente lo mismo.
-- \ir resuelve las rutas respecto a la ubicacion de este archivo, asi que puede
-- ejecutarse desde cualquier directorio.
--
-- Es idempotente: ejecutarlo dos veces no produce errores.
-- Funciona en PostgreSQL 13+ puro; si TimescaleDB esta instalado, la tabla de
-- telemetria se convierte automaticamente en hypertable.
-- =============================================================================

\set ON_ERROR_STOP on

\echo '==> 0001_init.sql: esquema transaccional (empresas, usuarios, flotas, vehiculos, conductores, dispositivos)'
\ir migrations/0001_init.sql

\echo '==> 0002_telemetry_timescale.sql: series temporales de telemetria GPS'
\ir migrations/0002_telemetry_timescale.sql

\echo ''
\echo 'Esquema creado correctamente.'
\echo 'Siguiente paso: define DATABASE_URL en .env y verifica con:'
\echo '  curl http://localhost:8080/health/ready'
