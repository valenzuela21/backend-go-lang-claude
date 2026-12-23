# AWS References

## 1. Propósito

Documentar los servicios AWS utilizados por la plataforma.

## 2. Arquitectura cloud

La infraestructura debe diseñarse considerando una arquitectura multi-cuenta mediante AWS Control Tower.

## 3. Servicios candidatos

| Servicio | Uso |
|---|---|
| ECS / EKS | Ejecución de servicios |
| MSK | Kafka administrado |
| RDS | PostgreSQL |
| S3 | Almacenamiento de archivos |
| Secrets Manager | Gestión de secretos |
| CloudWatch | Logs y métricas |
| IAM | Identidad y permisos |
| VPC | Redes privadas |
| ALB | Balanceo de carga |

La selección final dependerá de los requisitos de infraestructura y costos.

## 4. Documentación oficial

- https://docs.aws.amazon.com/
- https://aws.amazon.com/controltower/
- https://docs.aws.amazon.com/msk/
- https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/

## 5. Seguridad

- IAM con mínimo privilegio.
- Separación de ambientes.
- Redes privadas.
- Gestión centralizada de secretos.
- Cifrado en tránsito y reposo.
- Auditoría de infraestructura.

## 6. Infraestructura como código

Evaluar Terraform para gestionar infraestructura reproducible.