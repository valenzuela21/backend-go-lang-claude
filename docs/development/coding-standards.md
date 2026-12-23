# Go Coding Standards

## 1. Objetivo

Establecer estándares de programación para todos los módulos desarrollados en Go.

## 2. Convenciones

- Seguir Effective Go.
- Utilizar gofmt.
- Utilizar nombres descriptivos.
- Preferir funciones pequeñas.
- Evitar código duplicado.
- Mantener responsabilidades separadas.
- Evitar abstracciones innecesarias.

## 3. Manejo de errores

- Nunca ignorar errores sin justificación.
- Utilizar wrapping con %w cuando corresponda.
- Definir errores de dominio cuando sea necesario.
- Evitar panic para errores operativos.
- Retornar errores explícitamente.

## 4. Interfaces

- Preferir interfaces pequeñas.
- Declarar interfaces donde se necesitan.
- Evitar interfaces innecesarias.
- Diseñar dependencias testeables.

## 5. Concurrencia

- Utilizar goroutines de forma controlada.
- Utilizar context.Context.
- Evitar data races.
- Implementar cancelación de procesos.
- Gestionar correctamente canales y WaitGroups.

## 6. Context

Toda operación de red, base de datos o procesamiento que pueda cancelarse debe propagar context.Context.

## 7. Calidad

Ejecutar:

```bash
gofmt -w .
go vet ./...
go test ./...
```

Evaluar golangci-lint como herramienta adicional de análisis estático.