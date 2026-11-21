# SEC-006 — Plan controlado de despliegue

## Estado

- Migraciones 0016–0025 identificadas.
- Regresiones efimeras PG16 y PG17 aprobadas.
- Integracion SQL 0025 validada.
- Despliegue persistente: **NO AUTORIZADO**.
- Migrador de bases existentes: pendiente.
- Vinculacion historica Go con operador separado: pendiente.

## Orden y hashes de migraciones

| Orden | Archivo | SHA-256 |
|---|---|---|
| 0016 | `PG16_0016_sec006_identity_link_audit.sql` | `706f4e5a23ce1cf1c242ea6794a9e3d90b9d03a86679c610e717c4f3f0ed8562` |
| 0017 | `PG16_0017_sec006_link_approvals.sql` | `44c8c02025e5772b708d2082d6196c4d62ed5548b825013ffe6502792f806770` |
| 0018 | `PG16_0018_sec006_identity_write_guard.sql` | `00f17a92083e9bfe29e34d12c279b610a9abd4e6e1c4c2012e1b2a10c51ae111` |
| 0019 | `PG16_0019_sec006_operator_role.sql` | `68c725d427dfcec1e4b35d17d4c57b81072d85cf044fb1ffd56804016ac9695c` |
| 0020 | `PG16_0020_sec006_user_insert_privileges.sql` | `b8f746971fceec32df3b33c5bbea0b249e5ed1889386af3260d7a6d14e18470c` |
| 0021 | `PG16_0021_sec006_user_update_privileges.sql` | `338239350fe08633bcbe6414cea125c25c8f3889a7f7459ef6557a38c2e47211` |
| 0022 | `PG16_0022_sec006_admin_operator.sql` | `48315b33b56c2dd51555803fb0fa99e0206025e238f83db99eeaa1c20cbb41af` |
| 0023 | `PG16_0023_sec006_executor_principal.sql` | `808808cc05d558dd5f0f80622cb6eddd031b6b3c543346388dc2ffe0c382f298` |
| 0024 | `PG16_0024_sec006_atomic_admin_results.sql` | `71cd4d6aace69b96320f8962b97dba075ba16d42d0451f2173a83de53438a689` |
| 0025 | `PG16_0025_sec006_function_owners.sql` | `e595a82b252261fb4b4989dad691d103d8a14ffee4ce7eab5a975deee96fc9cd` |

## Condiciones obligatorias de despliegue

1. Identificar explicitamente la instancia PostgreSQL destino.
2. Confirmar el esquema y las migraciones previamente aplicadas.
3. Verificar compatibilidad del backend con los privilegios finales.
4. Realizar y comprobar un respaldo restaurable.
5. Ejecutar solo las migraciones pendientes, en orden.
6. Registrar version y checksum de cada migracion aplicada.
7. Detenerse ante discrepancias de checksum o esquema.
8. Comprobar roles, propietarios y permisos posteriores.
9. Validar la funcionalidad del backend con la identidad real.
10. No habilitar vinculacion historica hasta aprobar su flujo.

## Separacion de mecanismos

- `install.sh`: inicializacion de un entorno nuevo.
- Runner efimero: validacion y regresion.
- Migrador de actualizaciones: **pendiente de implementar**.

No ejecutar estas migraciones sobre una base persistente
mediante concatenacion directa o reinicializacion del volumen.
