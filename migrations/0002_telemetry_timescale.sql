-- =============================================================================
-- 0002_telemetry_timescale.sql - Series temporales de telemetria GPS
--
-- Este archivo funciona en PostgreSQL puro y en TimescaleDB:
--   - Sin la extension timescaledb, crea una tabla normal particionable mas tarde.
--   - Con la extension, la convierte en hypertable automaticamente.
--
-- Campos segun docs/database/timescaledb.md, seccion 2.
-- =============================================================================

BEGIN;

CREATE TABLE IF NOT EXISTS vehicle_telemetry (
    "time"          TIMESTAMPTZ NOT NULL,
    vehicle_id      UUID NOT NULL,
    company_id      UUID NOT NULL,
    device_id       UUID,
    latitude        DOUBLE PRECISION NOT NULL CHECK (latitude BETWEEN -90 AND 90),
    longitude       DOUBLE PRECISION NOT NULL CHECK (longitude BETWEEN -180 AND 180),
    speed           DOUBLE PRECISION CHECK (speed IS NULL OR speed >= 0),
    heading         DOUBLE PRECISION CHECK (heading IS NULL OR heading BETWEEN 0 AND 360),
    altitude        DOUBLE PRECISION,
    odometer        DOUBLE PRECISION CHECK (odometer IS NULL OR odometer >= 0),
    ignition_status BOOLEAN,
    battery_level   DOUBLE PRECISION CHECK (battery_level IS NULL OR battery_level BETWEEN 0 AND 100),
    received_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- La clave primaria incluye la columna de particionamiento, requisito de
    -- TimescaleDB, y de paso deduplica eventos repetidos del mismo dispositivo:
    -- la ingesta puede usar ON CONFLICT DO NOTHING (idempotencia).
    PRIMARY KEY (vehicle_id, "time")
);

COMMENT ON TABLE vehicle_telemetry IS
    'Series temporales de posicion y telemetria. Fechas en UTC. Se convierte en hypertable si TimescaleDB esta instalado.';
COMMENT ON COLUMN vehicle_telemetry."time" IS
    'Instante reportado por el dispositivo (no el de recepcion).';
COMMENT ON COLUMN vehicle_telemetry.received_at IS
    'Instante de recepcion en el backend. Permite detectar eventos tardios.';

-- Consulta principal: recorrido de un vehiculo en un rango temporal.
CREATE INDEX IF NOT EXISTS vehicle_telemetry_vehicle_time_idx
    ON vehicle_telemetry (vehicle_id, "time" DESC);

-- Consulta de monitoreo: ultima posicion de todos los vehiculos de una empresa.
CREATE INDEX IF NOT EXISTS vehicle_telemetry_company_time_idx
    ON vehicle_telemetry (company_id, "time" DESC);

COMMIT;

-- -----------------------------------------------------------------------------
-- Conversion a hypertable (solo si TimescaleDB esta disponible)
-- -----------------------------------------------------------------------------
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        RAISE NOTICE 'TimescaleDB no esta instalado: vehicle_telemetry queda como tabla normal.';
        RAISE NOTICE 'Para habilitarlo: CREATE EXTENSION timescaledb; y vuelve a ejecutar este archivo.';
        RETURN;
    END IF;

    IF EXISTS (
        SELECT 1 FROM timescaledb_information.hypertables
         WHERE hypertable_name = 'vehicle_telemetry'
    ) THEN
        RAISE NOTICE 'vehicle_telemetry ya es una hypertable.';
        RETURN;
    END IF;

    PERFORM create_hypertable(
        'vehicle_telemetry',
        'time',
        chunk_time_interval => INTERVAL '7 days',
        if_not_exists       => TRUE,
        migrate_data        => TRUE
    );
    RAISE NOTICE 'vehicle_telemetry convertida en hypertable (chunks de 7 dias).';
END
$$;

-- =============================================================================
-- Politicas opcionales de TimescaleDB
-- =============================================================================
-- Revisar contra el volumen real antes de activarlas (docs/database/timescaledb.md).
--
-- Compresion a partir de 30 dias:
--   ALTER TABLE vehicle_telemetry SET (
--       timescaledb.compress,
--       timescaledb.compress_segmentby = 'vehicle_id',
--       timescaledb.compress_orderby   = '"time" DESC'
--   );
--   SELECT add_compression_policy('vehicle_telemetry', INTERVAL '30 days');
--
-- Retencion a 365 dias:
--   SELECT add_retention_policy('vehicle_telemetry', INTERVAL '365 days');
--
-- Agregado continuo con resumen horario por vehiculo:
--   CREATE MATERIALIZED VIEW vehicle_telemetry_hourly
--   WITH (timescaledb.continuous) AS
--   SELECT vehicle_id,
--          company_id,
--          time_bucket(INTERVAL '1 hour', "time") AS bucket,
--          avg(speed)   AS avg_speed,
--          max(speed)   AS max_speed,
--          count(*)     AS samples
--     FROM vehicle_telemetry
--    GROUP BY vehicle_id, company_id, bucket;
-- =============================================================================
