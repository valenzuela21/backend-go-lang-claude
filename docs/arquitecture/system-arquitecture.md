# System Architecture

## 1. Descripción del sistema

Portal corporativo para el monitoreo y administración de flotas vehiculares.

La plataforma permite visualizar vehículos en tiempo real, consultar recorridos, monitorear eventos, gestionar alertas y analizar información de telemetría.

## 2. Stack tecnológico

| Componente | Tecnología |
|---|---|
| Frontend Web | React / Next.js |
| Aplicación móvil | React Native |
| Backend | Go / C# .NET |
| Mensajería | Apache Kafka |
| Base transaccional | PostgreSQL |
| Series temporales | TimescaleDB |
| Analítica | Apache Druid |
| Cloud | AWS |
| Contenedores | Docker |

## 3. Componentes principales

- API Gateway.
- Servicio de autenticación.
- Servicio de gestión de usuarios.
- Servicio de gestión de vehículos.
- Servicio de gestión de conductores.
- Servicio de monitoreo de flotas.
- Servicio de telemetría.
- Servicio de alertas.
- Servicio de reportes y analítica.

## 4. Flujo general de información

1. Los dispositivos GPS generan información de los vehículos.
2. Los datos son recibidos por los servicios de ingesta.
3. Kafka distribuye los eventos.
4. Los consumidores procesan la telemetría.
5. TimescaleDB almacena las series temporales.
6. PostgreSQL almacena información transaccional.
7. Druid procesa información analítica.
8. El backend expone los datos mediante APIs.
9. React y React Native consumen los servicios.

## 5. Principios arquitectónicos

- Arquitectura modular.
- Separación de responsabilidades.
- Comunicación mediante APIs REST y eventos.
- Procesamiento asíncrono.
- Escalabilidad horizontal.
- Observabilidad.
- Tolerancia a fallos.
- Seguridad por capas.

## 6. Consideraciones

Esta arquitectura representa la propuesta tecnológica inicial. Las decisiones definitivas deberán validarse durante el desarrollo.