# SEC-006 — Evidencia de integración del migrador Go

## Estado

- Resultado E3B3C7R-S5: **PASS**.
- PostgreSQL 16.15: **PASS**.
- PostgreSQL 17.11: **PASS**.
- Migraciones 0016–0025: ejecutadas mediante Go en clústeres efímeros independientes.
- Línea base 0001–0015 con seed MVP1: **PASS**.
- Fixture S5C: **PASS**.
- Verificadores de propietarios, operador y ejecutor: **PASS**.
- `apply` público: **DESHABILITADO**.
- Despliegue persistente: **NO AUTORIZADO**.

## Evidencia local de integración

| Motor | Registro local | SHA-256 |
|---|---|---|
| PostgreSQL 16 | `/tmp/sec006-c7r-s5-pg16-mR8ybnlD.log` | `9708bb7308e0ccafd3e4fa43cd0f730b74a2a5c25030de6a1eb6da7734004022` |
| PostgreSQL 17 | `/tmp/sec006-c7r-s5-pg17-vH9baILl.log` | `055903fbb6b87433d13f2c161de60720ff1971ad2637e892f71f0f4b114011ec` |

Los registros bajo `/tmp` son evidencia local y pueden desaparecer al limpiar el entorno.

## Integridad de fuentes Go

| Archivo | SHA-256 |
|---|---|
| `backend/cmd/sec006migrate/main.go` | `6a350c739fb0f63dda13d6bc1a71f1f9be09aab62cb271a4030c3f502d447d7f` |
| `backend/cmd/sec006migrate/history.go` | `83d377ce7ccf7862b69b3bb0047b94ea86c8329e3c2c7397d8fd27778c39fc36` |
| `backend/cmd/sec006migrate/pgstore.go` | `76960735601a05b41cb451f087445a8984dc5ea8453781834cae095fda0cbb76` |
| `backend/cmd/sec006migrate/main_test.go` | `fca4523bd9e0ee2e5da958b10307182d956ed569269fd143cf109b4269e111b9` |
| `backend/cmd/sec006migrate/history_test.go` | `61ecd3028ae7884fde1c58765c7a922304f15068a171aa94a7df5876aee10bc5` |
| `backend/cmd/sec006migrate/pgstore_test.go` | `07f4119641c3a28ce0157608ccae7004eee5b528eb55ad848cd83122ffa0790d` |
| `backend/cmd/sec006migrate/pgstore_ephemeral_integration_test.go` | `fb5d9cdfa0e5503e16d88b757a8983974ef4acf5a3fbdc351844d2b6021a644a` |
| `backend/cmd/sec006migrate/pgstore_real_migrations_ephemeral_test.go` | `1b734a9a08e63714ea02c8ac761a123daadce84e76ec31eca758c5e153cd1278` |

## Condiciones todavía pendientes

1. Definir y verificar una línea base confiable para instalaciones persistentes existentes.
2. Establecer un procedimiento autorizado para crear y adoptar el historial de migraciones.
3. Implementar un preflight que compruebe identidad, base destino, permisos, roles globales y estado del historial.
4. Probar recuperación, interrupciones y concurrencia bajo el flujo completo de despliegue.
5. Preparar respaldo y restauración verificados antes de cualquier actualización persistente.
6. Integrar las pruebas reproducibles en CI y revisar explícitamente los archivos para Git.

## Restricciones

No habilitar `apply` ni modificar `install.sh` a partir de este informe.

El resultado PASS corresponde a los entornos efímeros ensayados, no a una autorización de producción.

## Cierre de validación técnica

El cierre consolidado se documenta en
[SEC006_VALIDATION_CLOSURE.md](SEC006_VALIDATION_CLOSURE.md).

Validación técnica aprobada en PG16 y PG17.
`apply` público bloqueado.
Despliegue persistente no autorizado.
