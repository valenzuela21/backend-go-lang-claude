# Apache Kafka References

## 1. Propósito

Kafka será utilizado para distribuir eventos de telemetría y comunicación entre servicios.

## 2. Documentación oficial

- https://kafka.apache.org/documentation/
- https://kafka.apache.org/quickstart

## 3. Conceptos principales

- Producers.
- Consumers.
- Topics.
- Partitions.
- Consumer Groups.
- Offsets.
- Replication.
- Retention.
- Delivery semantics.

## 4. Aplicación en el proyecto

Eventos potenciales:

- vehicle.location.updated
- vehicle.telemetry.received
- vehicle.ignition.changed
- vehicle.speed.alert
- vehicle.status.changed

Los nombres definitivos deben establecerse en los contratos de eventos.

## 5. Reglas de implementación

- Diseñar contratos de eventos versionados.
- Gestionar errores de procesamiento.
- Implementar reintentos controlados.
- Evaluar Dead Letter Queues.
- Evitar procesar duplicados.
- Gestionar offsets correctamente.
- Implementar idempotencia en consumidores.

## 6. Integración Go

Evaluar clientes Kafka compatibles con Go y mantener una decisión documentada sobre la librería seleccionada.