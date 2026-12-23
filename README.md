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