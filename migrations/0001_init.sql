-- =============================================================================
-- 0001_init.sql - Esquema transaccional del MVP (PostgreSQL 13+)
-- Fleet Monitoring Platform
--
-- Convenciones (docs/database/postgresql.md):
--   - Tablas en plural y snake_case.
--   - Claves primarias UUID.
--   - Fechas en TIMESTAMPTZ y almacenadas en UTC.
--   - Claves foraneas explicitas e indices segun patrones de consulta.
--
-- Ejecucion:
--   psql "$DATABASE_URL" -f schema.sql
--
-- Es idempotente: puede ejecutarse varias veces sin error.
-- =============================================================================

BEGIN;

-- gen_random_uuid() es nativo desde PostgreSQL 13; no requiere extension.
-- En versiones anteriores, descomenta la linea siguiente:
-- CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- -----------------------------------------------------------------------------
-- Utilidad: mantener updated_at al dia en modificaciones hechas desde SQL.
-- La API tambien envia updated_at explicitamente; el trigger cubre los UPDATE
-- manuales para que el valor nunca quede obsoleto.
-- -----------------------------------------------------------------------------
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    -- now() ya es TIMESTAMPTZ: representa el instante correcto con independencia
    -- de la zona horaria de la sesion. No usar "now() AT TIME ZONE 'utc'" aqui,
    -- porque devuelve un timestamp sin zona y se reinterpretaria al asignarlo.
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- -----------------------------------------------------------------------------
-- RBAC: catalogo de roles y permisos
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS roles (
    code        TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE roles IS 'Catalogo de roles RBAC. users.role referencia roles.code.';

CREATE TABLE IF NOT EXISTS permissions (
    code        TEXT PRIMARY KEY,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_code       TEXT NOT NULL REFERENCES roles(code) ON DELETE CASCADE,
    permission_code TEXT NOT NULL REFERENCES permissions(code) ON DELETE CASCADE,
    PRIMARY KEY (role_code, permission_code)
);

-- -----------------------------------------------------------------------------
-- Empresas: raiz del aislamiento multiempresa
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS companies (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL CHECK (length(btrim(name)) BETWEEN 2 AND 150),
    tax_id     TEXT NOT NULL CHECK (length(btrim(tax_id)) BETWEEN 1 AND 30),
    email      TEXT NOT NULL CHECK (position('@' IN email) > 1),
    phone      TEXT NOT NULL DEFAULT '',
    is_active  BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT companies_tax_id_key UNIQUE (tax_id)
);

CREATE INDEX IF NOT EXISTS companies_is_active_idx ON companies (is_active);
CREATE INDEX IF NOT EXISTS companies_created_at_idx ON companies (created_at DESC);

DROP TRIGGER IF EXISTS companies_set_updated_at ON companies;
CREATE TRIGGER companies_set_updated_at
    BEFORE UPDATE ON companies
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- -----------------------------------------------------------------------------
-- Usuarios
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id    UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    email         TEXT NOT NULL CHECK (email = lower(email) AND position('@' IN email) > 1),
    password_hash TEXT NOT NULL,
    full_name     TEXT NOT NULL CHECK (length(btrim(full_name)) BETWEEN 1 AND 150),
    role          TEXT NOT NULL REFERENCES roles(code),
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email)
);

COMMENT ON COLUMN users.email IS 'Normalizado a minusculas por la aplicacion; el CHECK lo garantiza.';
COMMENT ON COLUMN users.password_hash IS 'bcrypt. Nunca almacenar contrasenas en claro.';

CREATE INDEX IF NOT EXISTS users_company_id_idx ON users (company_id);
CREATE INDEX IF NOT EXISTS users_company_role_idx ON users (company_id, role);

DROP TRIGGER IF EXISTS users_set_updated_at ON users;
CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- -----------------------------------------------------------------------------
-- Flotas
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS fleets (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id  UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    name        TEXT NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 120),
    description TEXT NOT NULL DEFAULT '',
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT fleets_company_name_key UNIQUE (company_id, name),
    -- Permite claves foraneas compuestas que garantizan la misma empresa.
    CONSTRAINT fleets_company_id_id_key UNIQUE (company_id, id)
);

CREATE INDEX IF NOT EXISTS fleets_company_id_idx ON fleets (company_id);

DROP TRIGGER IF EXISTS fleets_set_updated_at ON fleets;
CREATE TRIGGER fleets_set_updated_at
    BEFORE UPDATE ON fleets
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- -----------------------------------------------------------------------------
-- Vehiculos
-- Regla de negocio: todo vehiculo pertenece a una empresa; la flota es opcional.
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS vehicles (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    fleet_id   UUID,
    plate      TEXT NOT NULL CHECK (length(plate) BETWEEN 4 AND 20 AND plate = upper(plate)),
    brand      TEXT NOT NULL DEFAULT '',
    model      TEXT NOT NULL DEFAULT '',
    year       INTEGER NOT NULL DEFAULT 0 CHECK (year = 0 OR year BETWEEN 1900 AND 2100),
    vin        TEXT NOT NULL DEFAULT '' CHECK (vin = '' OR length(vin) BETWEEN 11 AND 17),
    status     TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'maintenance')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT vehicles_company_plate_key UNIQUE (company_id, plate),
    CONSTRAINT vehicles_company_id_id_key UNIQUE (company_id, id),
    -- La flota debe pertenecer a la misma empresa que el vehiculo.
    -- MATCH SIMPLE (por defecto): si fleet_id es NULL no se valida la referencia,
    -- lo que permite vehiculos sin flota.
    -- Se usa RESTRICT porque un SET NULL sobre una FK compuesta intentaria anular
    -- tambien company_id, que es NOT NULL. En PostgreSQL 15+ puede sustituirse por
    -- ON DELETE SET NULL (fleet_id).
    CONSTRAINT vehicles_fleet_same_company_fkey
        FOREIGN KEY (company_id, fleet_id) REFERENCES fleets (company_id, id) ON DELETE RESTRICT
);

COMMENT ON COLUMN vehicles.plate IS 'Normalizada por la aplicacion: mayusculas, sin espacios ni guiones.';

CREATE INDEX IF NOT EXISTS vehicles_company_status_idx ON vehicles (company_id, status);
CREATE INDEX IF NOT EXISTS vehicles_fleet_id_idx ON vehicles (fleet_id) WHERE fleet_id IS NOT NULL;

DROP TRIGGER IF EXISTS vehicles_set_updated_at ON vehicles;
CREATE TRIGGER vehicles_set_updated_at
    BEFORE UPDATE ON vehicles
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- -----------------------------------------------------------------------------
-- Conductores
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS drivers (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id         UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    full_name          TEXT NOT NULL CHECK (length(btrim(full_name)) BETWEEN 1 AND 150),
    document_id        TEXT NOT NULL CHECK (length(btrim(document_id)) BETWEEN 1 AND 30),
    license_number     TEXT NOT NULL DEFAULT '',
    license_expires_on DATE,
    phone              TEXT NOT NULL DEFAULT '',
    email              TEXT NOT NULL DEFAULT '',
    is_active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT drivers_company_document_key UNIQUE (company_id, document_id),
    CONSTRAINT drivers_company_id_id_key UNIQUE (company_id, id)
);

CREATE INDEX IF NOT EXISTS drivers_company_id_idx ON drivers (company_id);

DROP TRIGGER IF EXISTS drivers_set_updated_at ON drivers;
CREATE TRIGGER drivers_set_updated_at
    BEFORE UPDATE ON drivers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- -----------------------------------------------------------------------------
-- Dispositivos GPS
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS gps_devices (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id    UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    serial_number TEXT NOT NULL CHECK (length(btrim(serial_number)) BETWEEN 1 AND 60),
    imei          TEXT NOT NULL DEFAULT '' CHECK (imei = '' OR imei ~ '^[0-9]{14,17}$'),
    protocol      TEXT NOT NULL DEFAULT '',
    model         TEXT NOT NULL DEFAULT '',
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT gps_devices_company_serial_key UNIQUE (company_id, serial_number),
    CONSTRAINT gps_devices_company_id_id_key UNIQUE (company_id, id)
);

-- El IMEI es unico a nivel global, pero la cadena vacia se permite repetida.
CREATE UNIQUE INDEX IF NOT EXISTS gps_devices_imei_key ON gps_devices (imei) WHERE imei <> '';
CREATE INDEX IF NOT EXISTS gps_devices_company_id_idx ON gps_devices (company_id);

DROP TRIGGER IF EXISTS gps_devices_set_updated_at ON gps_devices;
CREATE TRIGGER gps_devices_set_updated_at
    BEFORE UPDATE ON gps_devices
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- -----------------------------------------------------------------------------
-- Historial de asignaciones dispositivo <-> vehiculo
-- Regla de negocio: un vehiculo puede tener varios dispositivos a lo largo de su
-- vida util, pero solo uno activo a la vez.
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS vehicle_device_assignments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id  UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    vehicle_id  UUID NOT NULL,
    device_id   UUID NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    released_at TIMESTAMPTZ,
    notes       TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT vda_vehicle_fkey FOREIGN KEY (company_id, vehicle_id)
        REFERENCES vehicles (company_id, id) ON DELETE CASCADE,
    CONSTRAINT vda_device_fkey FOREIGN KEY (company_id, device_id)
        REFERENCES gps_devices (company_id, id) ON DELETE CASCADE,
    CONSTRAINT vda_period_check CHECK (released_at IS NULL OR released_at >= assigned_at)
);

-- Un unico dispositivo activo por vehiculo y un unico vehiculo activo por dispositivo.
CREATE UNIQUE INDEX IF NOT EXISTS vda_active_vehicle_key
    ON vehicle_device_assignments (vehicle_id) WHERE released_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS vda_active_device_key
    ON vehicle_device_assignments (device_id) WHERE released_at IS NULL;
CREATE INDEX IF NOT EXISTS vda_company_vehicle_idx
    ON vehicle_device_assignments (company_id, vehicle_id, assigned_at DESC);

-- -----------------------------------------------------------------------------
-- Historial de asignaciones conductor <-> vehiculo
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS driver_assignments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id  UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    vehicle_id  UUID NOT NULL,
    driver_id   UUID NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    released_at TIMESTAMPTZ,
    notes       TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT da_vehicle_fkey FOREIGN KEY (company_id, vehicle_id)
        REFERENCES vehicles (company_id, id) ON DELETE CASCADE,
    CONSTRAINT da_driver_fkey FOREIGN KEY (company_id, driver_id)
        REFERENCES drivers (company_id, id) ON DELETE CASCADE,
    CONSTRAINT da_period_check CHECK (released_at IS NULL OR released_at >= assigned_at)
);

-- Un unico conductor activo por vehiculo.
CREATE UNIQUE INDEX IF NOT EXISTS da_active_vehicle_key
    ON driver_assignments (vehicle_id) WHERE released_at IS NULL;
CREATE INDEX IF NOT EXISTS da_company_driver_idx
    ON driver_assignments (company_id, driver_id, assigned_at DESC);
CREATE INDEX IF NOT EXISTS da_company_vehicle_idx
    ON driver_assignments (company_id, vehicle_id, assigned_at DESC);

-- -----------------------------------------------------------------------------
-- Auditoria de operaciones criticas (docs/development/security.md, seccion 7)
-- -----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS audit_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id  UUID REFERENCES companies(id) ON DELETE SET NULL,
    user_id     UUID REFERENCES users(id) ON DELETE SET NULL,
    action      TEXT NOT NULL,
    entity      TEXT NOT NULL,
    entity_id   UUID,
    result      TEXT NOT NULL DEFAULT 'success' CHECK (result IN ('success', 'failure')),
    metadata    JSONB NOT NULL DEFAULT '{}'::jsonb,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS audit_logs_company_occurred_idx
    ON audit_logs (company_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_entity_idx ON audit_logs (entity, entity_id);

-- -----------------------------------------------------------------------------
-- Datos semilla: roles y permisos base
-- -----------------------------------------------------------------------------
INSERT INTO roles (code, name, description) VALUES
    ('platform_admin', 'Administrador de plataforma', 'Administra todas las empresas de la plataforma'),
    ('company_admin',  'Administrador de empresa',    'Administra una unica empresa y sus usuarios'),
    ('operator',       'Operador',                    'Opera la flota de su empresa'),
    ('viewer',         'Consulta',                    'Solo lectura sobre su empresa')
ON CONFLICT (code) DO NOTHING;

INSERT INTO permissions (code, description) VALUES
    ('companies.read',   'Consultar empresas'),
    ('companies.write',  'Crear y modificar empresas'),
    ('users.read',       'Consultar usuarios'),
    ('users.write',      'Crear y modificar usuarios'),
    ('fleets.read',      'Consultar flotas'),
    ('fleets.write',     'Crear y modificar flotas'),
    ('vehicles.read',    'Consultar vehiculos'),
    ('vehicles.write',   'Crear y modificar vehiculos'),
    ('vehicles.delete',  'Eliminar vehiculos'),
    ('drivers.read',     'Consultar conductores'),
    ('drivers.write',    'Crear y modificar conductores'),
    ('devices.read',     'Consultar dispositivos GPS'),
    ('devices.write',    'Registrar y modificar dispositivos GPS'),
    ('telemetry.read',   'Consultar telemetria e historicos'),
    ('telemetry.write',  'Ingestar telemetria'),
    ('monitoring.read',  'Consultar el monitoreo en tiempo real'),
    ('reports.read',     'Consultar reportes')
ON CONFLICT (code) DO NOTHING;

-- platform_admin: todos los permisos.
INSERT INTO role_permissions (role_code, permission_code)
SELECT 'platform_admin', code FROM permissions
ON CONFLICT DO NOTHING;

-- company_admin: todo dentro de su empresa, salvo crear empresas.
INSERT INTO role_permissions (role_code, permission_code)
SELECT 'company_admin', code FROM permissions WHERE code <> 'companies.write'
ON CONFLICT DO NOTHING;

-- operator: lectura general y escritura operativa.
INSERT INTO role_permissions (role_code, permission_code)
SELECT 'operator', code FROM permissions
WHERE code IN ('companies.read', 'fleets.read', 'vehicles.read', 'vehicles.write',
               'drivers.read', 'drivers.write', 'devices.read', 'telemetry.read',
               'telemetry.write', 'monitoring.read', 'reports.read')
ON CONFLICT DO NOTHING;

-- viewer: solo lectura.
INSERT INTO role_permissions (role_code, permission_code)
SELECT 'viewer', code FROM permissions WHERE code LIKE '%.read'
ON CONFLICT DO NOTHING;

COMMIT;

-- =============================================================================
-- Primer usuario
-- =============================================================================
-- La forma recomendada de crear la primera empresa con su administrador es el
-- endpoint publico:
--
--   curl -X POST http://localhost:8080/api/v1/auth/register \
--     -H 'Content-Type: application/json' \
--     -d '{"company_name":"Transportes Demo","tax_id":"900123456",
--          "company_email":"contacto@demo.com","admin_name":"Ada Lovelace",
--          "admin_email":"ada@demo.com","password":"cambiar-esta-clave"}'
--
-- Ese endpoint crea al usuario con rol company_admin. Para promoverlo a
-- administrador de plataforma, una vez creado:
--
--   UPDATE users SET role = 'platform_admin' WHERE email = 'ada@demo.com';
--
-- No se insertan usuarios semilla aqui: requeriria incrustar un hash bcrypt
-- conocido en el repositorio, lo que equivale a una credencial por defecto.
-- =============================================================================
