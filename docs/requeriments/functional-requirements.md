# Functional Requirements

## 1. Descripción

Portal corporativo para el monitoreo, administración y control de flotas vehiculares.

## 2. Módulos funcionales

### 2.1 Autenticación
- Inicio de sesión.
- Cierre de sesión.
- Recuperación de contraseña.
- Gestión de sesiones.
- Control de acceso.

### 2.2 Gestión de empresas
- Registrar empresas.
- Editar información.
- Consultar empresas.
- Activar y desactivar empresas.

### 2.3 Gestión de vehículos
- Registrar vehículos.
- Editar información.
- Asociar vehículos a flotas.
- Consultar información.
- Consultar historial.

### 2.4 Gestión de conductores
- Registrar conductores.
- Actualizar información.
- Asociar conductores a vehículos.
- Consultar historial de asignaciones.

### 2.5 Monitoreo de flotas
- Visualizar vehículos en tiempo real.
- Consultar última ubicación.
- Visualizar velocidad.
- Consultar estado de ignición.
- Consultar recorridos históricos.
- Filtrar por empresa, flota y vehículo.

### 2.6 Telemetría
- Recibir información GPS.
- Procesar eventos.
- Almacenar coordenadas.
- Consultar históricos.
- Detectar eventos anormales.

### 2.7 Alertas
- Exceso de velocidad.
- Pérdida de comunicación.
- Entrada y salida de geocercas.
- Eventos de ignición.
- Alertas configurables.

### 2.8 Reportes
- Distancia recorrida.
- Tiempo de conducción.
- Tiempo detenido.
- Velocidad promedio.
- Historial de recorridos.
- Reportes por vehículo y flota.

## 3. Reglas de implementación

Cada funcionalidad debe desarrollarse mediante:

1. Análisis del requisito.
2. Diseño técnico.
3. Diseño de base de datos.
4. Implementación backend.
5. Pruebas automatizadas.
6. Documentación.
7. Validación funcional.

## 4. Estado de funcionalidades

Cada requisito debe identificarse como:

- PENDING.
- IN_PROGRESS.
- COMPLETED.
- BLOCKED.

No marcar una funcionalidad como completada sin pruebas y validación.