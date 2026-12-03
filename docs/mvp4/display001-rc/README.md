# Poli-REDI MVP4 — Aceptacion Release Candidate

Fecha de aceptacion: 2026-12-02.

## Resultados tecnicos

- T8.1: recuperacion de infraestructura existente.
- T8.2: tres imagenes OCI independientes, UID 100.
- T8.3A: PostgreSQL 16, TLS 1.3 y verify-full.
- T8.3B: API y AdminExecutor con secretos separados.
- T8.4: frontend compilado servido por Caddy, UID 1000.
- T8.5: housekeeping OCI independiente.
- T8.6A: recreacion integral de contenedores,
  persistencia del volumen y recuperacion de servicios.

## Aceptacion manual T8.6B

Resultados reportados por el operador:

- [x] Pantalla informativa con nueve instalaciones.
- [x] Modo television y pantalla completa.
- [x] Autenticacion Microsoft Entra.
- [x] Dashboard y disponibilidad.
- [x] Consulta de usuarios.
- [x] Operacion administrativa OBO real.
- [x] Verificacion de auditoria.

## Hallazgos y correcciones

1. Quadlet genero correctamente las unidades.
   La resolucion por nombre mediante systemd-analyze
   verify bloqueo el procedimiento inicial.

2. Caddyfile y archivos estaticos heredaron permisos
   restrictivos del contexto de construccion.
   Se corrigieron los permisos dentro de la imagen.

3. Caddy incorporaba cap_net_bind_service=ep.
   El binario no podia ejecutarse con DropCapability=all.
   Se reprodujo el fallo y se elimino la capacidad
   mediante la creacion de un archivo nuevo.
   CapEff=0, CapBnd=0 y NoNewPrivs=1.

4. El contador inicial de housekeeping podia contabilizar
   dos veces la misma ejecucion.
   Se verificaron dos ciclos distintos separados por
   61 segundos.

5. Se reporto una incidencia transitoria de acceso
   desde el navegador. El acceso fue recuperado,
   sin establecer la causa exacta.

## Infraestructura reproducible

Plantillas disponibles en:

infra/local/quadlet/mvp4-rc/

Las referencias a secretos no contienen sus valores.
Las variables @RC_ROOT@ y @PODMAN_BIN@ deben resolverse
durante la instalacion.

## Marcadores de evidencia

- POLIREDI-TURBO-T8-IMAGES-PASS
- POLIREDI-TURBO-T8-DATABASE-TLS-PASS
- POLIREDI-TURBO-T8-SEC006-RUNTIME-PASS
- POLIREDI-TURBO-T8-CADDY-HOUSEKEEPING-PASS
- POLIREDI-TURBO-T8-RC-RECOVERY-PASS

## Limitaciones pendientes de produccion

- Respaldo actualizado de la base publicada.
- Ensayo de rollback con datos actuales.
- Autorizacion de migraciones y exposicion publica.
- Fijacion de imagenes base mediante digest.
- Revision de vulnerabilidades de imagenes y dependencias.
- Red dedicada para el proxy, sin acceso amplio
  al loopback del host.
- HTTPS en el acceso publicado.
- Renovacion de certificados y rotacion de secretos.
- Supervision ante fallos individuales de servicios.
- Arranque automatico y recuperacion completa de WSL.

El RC utiliza una copia aislada de la base.
No constituye autorizacion de despliegue institucional.
