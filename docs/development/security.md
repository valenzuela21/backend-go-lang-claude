# Security Standards

## 1. Objetivo

Establecer los controles de seguridad del backend.

## 2. Autenticación

- Implementar autenticación mediante JWT u otro mecanismo aprobado.
- Validar firma, expiración y emisor de tokens.
- Gestionar correctamente sesiones y renovación de tokens.
- No confiar en datos enviados por el cliente.

## 3. Autorización

- Aplicar RBAC cuando corresponda.
- Validar permisos en cada operación protegida.
- Aislar los datos de cada empresa.
- Evitar accesos entre organizaciones sin autorización.

## 4. Protección de APIs

- Validación de entradas.
- Rate limiting.
- CORS controlado.
- Protección contra SQL Injection.
- Límites de tamaño de solicitudes.
- Timeouts.
- Manejo seguro de errores.

## 5. Gestión de secretos

- Utilizar variables de entorno.
- Utilizar AWS Secrets Manager cuando corresponda.
- No almacenar secretos en Git.
- Rotar credenciales.

## 6. Base de datos

- Aplicar mínimo privilegio.
- Utilizar conexiones seguras.
- Parametrizar consultas.
- Evitar exponer información sensible.

## 7. Auditoría

Registrar eventos relevantes:

- Inicio de sesión.
- Cambios de permisos.
- Modificaciones de vehículos.
- Cambios de configuración.
- Operaciones administrativas.

## 8. Logs

Nunca registrar:

- Contraseñas.
- Tokens completos.
- Secretos.
- Credenciales.
- Información sensible innecesaria.