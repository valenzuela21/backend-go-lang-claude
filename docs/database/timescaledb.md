# TimescaleDB Architecture

## 1. Propósito

TimescaleDB será utilizado para almacenar y consultar información temporal de alta frecuencia generada por los dispositivos GPS y sensores de los vehículos.

## 2. Datos de telemetría

Cada registro podrá contener:

- vehicle_id
- device_id
- time
- latitude
- longitude
- speed
- heading
- altitude
- odometer
- ignition_status
- battery_level

Los campos definitivos dependerán de los dispositivos y protocolos soportados.

## 3. Hypertables

Las tablas de telemetría deberán evaluarse para convertirse en hypertables.

Ejemplo conceptual:

```sql
CREATE TABLE vehicle_telemetry (
    time TIMESTAMPTZ NOT NULL,
    vehicle_id UUID NOT NULL,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    speed DOUBLE PRECISION,
    heading DOUBLE PRECISION
);
```

La conversión a hypertable y la estrategia de particionamiento deberán implementarse mediante migraciones compatibles con la versión instalada.

## 4. Estrategia de almacenamiento

- Optimizar consultas por vehículo y rango temporal.
- Evaluar índices compuestos.
- Configurar políticas de retención.
- Evaluar compresión.
- Utilizar agregaciones temporales.
- Evitar consultas que recorran períodos innecesarios.

## 5. Consultas principales

- Última ubicación de cada vehículo.
- Historial de recorridos.
- Velocidad promedio.
- Distancia recorrida.
- Tiempo detenido.
- Eventos de exceso de velocidad.
- Telemetría por rango de fechas.

## 6. Rendimiento

Considerar:

- Batch inserts.
- Escrituras concurrentes.
- Continuous aggregates cuando sean útiles.
- Retención de datos.
- Consultas eficientes por intervalos temporales.

## 7. Integración

Los consumidores de Kafka procesarán los eventos y persistirán la telemetría en TimescaleDB.

Se deben considerar idempotencia, duplicados, eventos tardíos y reintentos.