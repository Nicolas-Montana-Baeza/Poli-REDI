# SEC-006 S5D4B2: ejecutor administrativo aislado

> **Nota de vigencia (2026-11-29):** Este documento conserva el estado histórico del diseño. No debe interpretarse como el estado actual de implementación. Consultar `docs/mvp4/sec006-identidad-entra-cierre.md` y `docs/mvp4/cierre-tecnico-mvp4.md`. La validación local no autoriza despliegue institucional.

Estado: DISEÑO. No implementado ni habilitado.

## 1. Objetivo

Permitir operaciones administrativas privilegiadas sin
entregar al backend publico credenciales capaces de
modificar directamente roles, bloqueos o identidades.

## 2. Componentes

### API publica

- Conserva el rol PostgreSQL `poliredi_app`.
- No obtiene credenciales de los roles operadores.
- No puede ejecutar funciones administrativas privilegiadas.
- No confia en actorID recibido desde el cliente.
- Conserva los contratos HTTP existentes.

### Ejecutor administrativo

- Proceso y despliegue independientes.
- No expone rutas administrativas a Internet.
- Valida nuevamente el JWT institucional.
- Exige tenant, issuer, audience y firma correctos.
- Obtiene el actor desde tenant_id + entra_oid.
- Reconsulta is_admin e is_blocked antes de operar.
- No permite autenticacion de desarrollo.
- Rechaza llamadas sin identidad institucional verificada.
- No acepta actorID como fuente de identidad.

### PostgreSQL

- Credencial independiente del runtime publico.
- Permisos minimos para asumir el rol operador.
- Sin privilegios de propietario ni superusuario.
- Transacciones SERIALIZABLE.
- SET LOCAL ROLE dentro de la transaccion.
- Auditoria y modificacion atomicas.
- Credenciales no compartidas con la API publica.

## 3. Operaciones permitidas

- Cambiar rol administrativo.
- Bloquear o desbloquear usuarios.
- Consultar el resultado y su auditoria.

La vinculacion historica de identidades utiliza
otro operador y requiere una aprobacion institucional
independiente.

## 4. Controles obligatorios

- Actor inexistente: rechazar.
- Actor sin rol administrador: rechazar.
- Actor bloqueado: rechazar.
- Autogestion administrativa: rechazar.
- Destino inexistente: rechazar.
- Cambio repetido: rechazar.
- Ultimo administrador activo: proteger.
- Solicitudes concurrentes: preservar invariantes.
- Error de auditoria: rollback completo.
- Fallo del ejecutor: operacion cerrada, sin fallback
  a escrituras privilegiadas desde poliredi_app.

## 5. Pruebas necesarias

1. La API publica no conoce secretos del ejecutor.
2. El rol runtime no puede asumir roles operadores.
3. El ejecutor rechaza JWT invalido o de otro tenant.
4. No puede suplantarse un actor mediante un ID.
5. Los cambios y auditorias son atomicos.
6. Se preservan los contratos HTTP publicos.
7. Los cambios concurrentes no eliminan al ultimo admin.
8. El sistema falla de forma cerrada.
9. La configuracion de desarrollo no habilita
   operaciones administrativas privilegiadas.
10. Las pruebas usan exclusivamente PostgreSQL efimero.

## 6. Restricciones de despliegue

No modificar install.sh ni bases existentes mientras
los contratos y pruebas anteriores no esten completos.

El operador NOLOGIN no constituye una conexion por si
mismo: el futuro ejecutor requerira un principal de
conexion distinto del runtime publico y estrictamente
limitado para asumir el rol correspondiente.

## 7. Estado

S5D4B1: validado.
S5D4B2: pendiente de implementacion.
SEC-006: abierto.
