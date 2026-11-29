# SEC-006 S5 - Vinculacion historica supervisada

> **Nota de vigencia (2026-11-29):** Este documento conserva el estado histórico del diseño. No debe interpretarse como el estado actual de implementación. Consultar `docs/mvp4/sec006-identidad-entra-cierre.md` y `docs/mvp4/cierre-tecnico-mvp4.md`. La validación local no autoriza despliegue institucional.

Fecha: 2026-11-15
Estado: DISEÑO PROPUESTO - NO IMPLEMENTADO

## Objetivo

Permitir que una identidad Entra verificada quede
asociada a su cuenta historica de Poli-REDI.

Debe conservar users.id, reservas, RUT, permisos,
bloqueos y registros de auditoria existentes.

## Restricciones de seguridad

- Nunca vincular automaticamente por correo.
- Nunca transferir privilegios por coincidencia de nombre.
- Requerir tenant_id y entra_oid validos.
- Requerir cuenta historica identificada explicitamente.
- Requerir identidad institucional comprobada.
- Requerir autorizacion administrativa documentada.
- Requerir aprobacion independiente para cuentas privilegiadas.
- Rechazar identidades ya vinculadas a otros usuarios.
- Rechazar usuarios con identidad externa distinta.
- No registrar JWT, contrasenas ni credenciales.

## Operacion transaccional

1. Validar solicitud y referencia de autorizacion.
2. Verificar administrador activo y autorizado.
3. Bloquear filas relevantes mediante PostgreSQL.
4. Verificar que el usuario de destino existe.
5. Comprobar que tenant_id y entra_oid estan vacios.
6. Comprobar ausencia de colisiones de identidad.
7. Actualizar exclusivamente los campos de identidad.
8. Insertar auditoria de vinculacion.
9. Confirmar ambas escrituras atomicamente.
10. Devolver una respuesta sin informacion tecnica.

Si falla cualquier comprobacion, realizar rollback.

## Auditoria requerida

Crear una tabla especifica para registrar:

- Identificador de la cuenta local vinculada.
- Identificador del administrador ejecutor.
- Tenant y OID asociados.
- Referencia de solicitud aprobada.
- Justificacion institucional.
- Fecha y hora de vinculacion.

La auditoria debe ser de solo insercion para el
rol de ejecucion y no permitir modificaciones
o eliminaciones mediante la aplicacion.

No reutilizar user_access_audit ni user_role_audit.

## Pruebas obligatorias

- Vinculacion historica valida.
- Cuenta administradora sin aprobacion independiente.
- Usuario destino inexistente.
- Cuenta ya vinculada.
- Identidad externa ocupada por otro usuario.
- Identificadores incompletos o invalidos.
- Administrador sin permisos.
- Administrador bloqueado.
- Solicitudes concurrentes de vinculacion.
- Rollback cuando falla la escritura de auditoria.
- Conservacion de users.id y referencias existentes.
- Proteccion contra filtracion de datos tecnicos.

## Despliegue

Implementar y validar exclusivamente mediante
PostgreSQL 16 efimero durante el desarrollo.

No ejecutar vinculaciones sobre datos habituales
hasta contar con aprobacion institucional,
respaldo, procedimiento de recuperacion y
verificacion de identidad externa.

El flujo de desarrollo DEV_AUTH_ENABLED debe
permanecer deshabilitado en produccion.

## Estado

S1-S4: VALIDADO Y PUBLICADO.
S5: DISEÑO PENDIENTE DE IMPLEMENTACION Y PRUEBAS.
SEC-006: ABIERTO.
