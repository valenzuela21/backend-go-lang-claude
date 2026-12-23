# Business Rules

## 1. Multiempresa

- El sistema debe permitir gestionar múltiples empresas.
- Cada empresa administra sus propias flotas.
- Los usuarios solo pueden acceder a información autorizada.
- Los datos deben estar aislados entre organizaciones.

## 2. Vehículos

- Cada vehículo debe pertenecer a una empresa.
- Un vehículo puede estar asociado a una flota.
- Un vehículo puede tener uno o varios dispositivos registrados a lo largo de su vida útil.
- Debe existir historial de asignaciones.

## 3. Conductores

- Los conductores deben poder asociarse a vehículos.
- Las asignaciones deben registrar fechas de inicio y finalización.
- Debe conservarse el historial de asignaciones.

## 4. Telemetría

- Cada registro debe estar asociado a un dispositivo y vehículo válido.
- Las coordenadas deben cumplir rangos geográficos válidos.
- Las fechas deben manejarse en UTC.
- Los eventos duplicados deben gestionarse.
- Los datos históricos deben conservar su trazabilidad.

## 5. Monitoreo

- La última ubicación debe corresponder al último evento válido.
- Los vehículos sin comunicación deben identificarse como desconectados según un umbral configurable.
- Los estados deben distinguirse de acuerdo con las reglas operativas.

## 6. Alertas

- Las alertas deben generarse según reglas configurables.
- Deben conservar fecha, tipo, vehículo y descripción.
- Debe existir historial de alertas.
- Se debe evitar generar notificaciones duplicadas cuando corresponda.

## 7. Auditoría

Las operaciones críticas deben registrar:

- Usuario responsable.
- Acción realizada.
- Fecha y hora.
- Entidad afectada.
- Resultado de la operación.

## 8. Consideraciones

Estas reglas representan una propuesta inicial. Deben validarse con los responsables funcionales del negocio antes de convertirse en reglas definitivas.