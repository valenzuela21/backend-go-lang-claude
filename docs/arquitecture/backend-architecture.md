# Backend Architecture

## 1. Objetivo

Definir la arquitectura interna del backend desarrollado en Go para el sistema de monitoreo de flotas.

## 2. Arquitectura

Utilizar una arquitectura modular basada en separación de responsabilidades y principios de Clean Architecture cuando aporten valor.

## 3. Estructura propuesta

```text
backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   ├── interfaces/
│   └── platform/
├── migrations/
├── configs/
├── pkg/
├── tests/
├── docs/
├── go.mod
└── README.md
```

## 4. Responsabilidades

### Domain
Entidades, reglas de negocio y contratos del dominio.

### Application
Casos de uso y coordinación de operaciones.

### Infrastructure
Implementaciones de PostgreSQL, TimescaleDB, Kafka y servicios externos.

### Interfaces
Handlers HTTP, DTOs, rutas y middleware.

### Platform
Configuraciones compartidas, logging, observabilidad y utilidades de infraestructura.

## 5. Reglas

- Los handlers no contienen lógica de negocio.
- Los repositories abstraen el acceso a datos.
- Los servicios de aplicación ejecutan los casos de uso.
- Las dependencias deben apuntar hacia el dominio.
- Utilizar interfaces pequeñas.
- Manejar errores explícitamente.
- Mantener módulos independientes.

## 6. APIs

- Utilizar REST.
- Versionar endpoints.
- Validar las entradas.
- Utilizar códigos HTTP adecuados.
- Mantener contratos consistentes.
- Documentar mediante OpenAPI.

## 7. Configuración

Utilizar variables de entorno para configuración sensible y específica del entorno.

No almacenar credenciales en el código.