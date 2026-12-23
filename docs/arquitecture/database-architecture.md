# Database Architecture

## 1. Objetivo

Definir la estrategia de persistencia de datos para el sistema de monitoreo de flotas.

## 2. Motores de almacenamiento

### PostgreSQL
Utilizado para información transaccional:

- Usuarios.
- Empresas.
- Vehículos.
- Conductores.
- Dispositivos GPS.
- Configuración de flotas.
- Permisos.
- Alertas y eventos administrativos.

### TimescaleDB
Utilizado para información temporal:

- Posición GPS.
- Latitud y longitud.
- Velocidad.
- Dirección.
- Kilometraje.
- Estado del vehículo.
- Telemetría.
- Historial de recorridos.

### Apache Druid
Utilizado para consultas analíticas y agregaciones de grandes volúmenes de datos.

## 3. Estrategia de persistencia

- PostgreSQL para operaciones transaccionales.
- TimescaleDB para series temporales.
- Druid para analítica.
- Identificadores consistentes entre sistemas.
- Sincronización mediante eventos cuando corresponda.

## 4. Reglas

- Utilizar migraciones versionadas.
- Definir índices según los patrones de consulta.
- Evitar duplicación innecesaria.
- Implementar políticas de retención.
- Diseñar estrategias de respaldo.
- Evaluar particionamiento y compresión.
- Documentar relaciones y restricciones.

## 5. Rendimiento

Priorizar consultas eficientes, paginación, índices adecuados y operaciones por lotes para grandes volúmenes de información.