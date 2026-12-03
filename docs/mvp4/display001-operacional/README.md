# DISPLAY-001: habilitacion operativa integrada

## Alcance

Ensayo local integrado del MVP4 sobre PostgreSQL 16,
Microsoft Entra ID, SEC-006 y frontend Vue.

Fecha de aceptacion: 2026-12-02.

Base funcional: bcb9e44.

## Incrementos funcionales

- 338a9df: catalogo publico de instalaciones y proyeccion
  de reservas pendientes vencidas.
- 5c98f11: ejecutable independiente de mantenimiento
  de reservas y pruebas de integracion.

## Resultados acumulados

| Incremento | Resultado reportado |
|---|---|
| T1 | Pruebas funcionales y regresiones DISPLAY-001 |
| T2 | Catalogo independiente y proyeccion de caducidad |
| T3 | Compilacion y respaldo de PostgreSQL |
| T4 | Ensayo aislado de migraciones 0016-0029 |
| T5A | Consulta publica sobre base migrada |
| T5B | Regresiones SEC-006 y REP-002 |
| T5C | Pruebas Vue y modo television |
| T5D | Mantenimiento persistente e idempotencia |
| T5E | Arranque integrado |
| T5F | Aceptacion funcional reportada por operador |
| T5G | Temporizador y recuperacion controlada |

## Configuracion Microsoft Entra

Aplicaciones:

- Poli-REDI Frontend.
- Poli-REDI API.
- Poli-REDI AdminExecutor.

El ejecutor utiliza tokens v2 y el scope delegado
PoliREDI.Admin.Execute, con consentimiento administrativo.

La API publica realiza el intercambio OBO mediante
una credencial confidencial.

No se almacenan secretos ni tokens en Git.

## Aceptacion operativa

- [x] Pantalla informativa con nueve instalaciones.
- [x] Rotacion automatica.
- [x] Pantalla completa.
- [x] Inicio de sesion Microsoft Entra.
- [x] Acceso al dashboard.
- [x] Consulta de usuarios.
- [x] Operacion administrativa OBO real.
- [x] Verificacion de auditoria.
- [x] Temporizador de mantenimiento.
- [x] Recuperacion tras reinicio controlado.

Los primeros ocho resultados fueron reportados por
el operador durante la aceptacion manual.

El temporizador y el reinicio se comprobaron mediante
salida de terminal.

## Hallazgo operativo

T5G detecto un ciclo entre basic.target, timers.target
y poliredi-mvp4-lab.service.

T5G-R1 elimino la dependencia de arranque del temporizador
hacia el servicio principal.

El servicio de mantenimiento conserva la dependencia
del laboratorio.

Se implemento arranque secuencial con comprobacion
de disponibilidad de PostgreSQL.

## Evidencia

POLIREDI-TURBO-T5E-STARTUP-PASS
POLIREDI-TURBO-T5G-OPERATIONS-PASS

Consultar evidencia-operativa.txt.

Las plantillas systemd son referencias del laboratorio,
no unidades listas para despliegue de produccion.

## Limitaciones y pendientes

- No se ha intervenido la base de datos publicada.
- No se ha realizado el corte del servidor publicado.
- No se ha certificado la recuperacion tras apagar WSL.
- El servicio oneshot no supervisa continuamente
  fallos individuales de los contenedores.
- Los certificados TLS del laboratorio son temporales.
- PostgreSQL usa una excepcion TLS de loopback aislado.
- El frontend utiliza Vite Preview.
- Se requiere configuracion definitiva de infraestructura.
- Se requiere respaldo actualizado y ensayo de rollback.
- Se requiere autorizacion institucional de despliegue
  y exposicion de DISPLAY-001.

El ensayo local no modifica el acta de cierre
institucional ni constituye autorizacion de produccion.
