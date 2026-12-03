# Operacion DEMO

## Requisitos

Debian, Podman rootless, Quadlet, systemd,
OpenSSL, Python 3, Node.js, npm y Tailscale.

## Procedimiento de despliegue

1. Verificar imagenes OCI del manifiesto HOTFIX-001.
2. Crear red, pod y volumen independientes.
3. Generar certificados y secretos PostgreSQL.
4. Restaurar el dataset sintetico.
5. Aprovisionar el login restringido del Executor.
6. Verificar TLS y restricciones SEC-006.
7. Configurar API y Executor mediante Quadlet.
8. Compilar frontend con API relativa y Entra.
9. Registrar las URI SPA del dominio HTTPS.
10. Desplegar la variante Caddy DEMO R10-TS.
11. Configurar target systemd y Housekeeping.
12. Habilitar Tailscale Funnel con autorizacion.
13. Validar las funcionalidades desde el navegador.

Plantillas originales:

- infra/local/quadlet/mvp4-rc/hardened/
- docs/mvp4/hotfix001/

## Administracion

    systemctl --user status poliredi-mvp4-demo.target

    systemctl --user start poliredi-mvp4-demo.target

    systemctl --user stop poliredi-mvp4-demo.target

    systemctl --user restart poliredi-mvp4-demo.target

## Comprobacion

    curl -fsS http://localhost:15177/api/health

    systemctl --user list-timers poliredi-mvp4-demo-housekeeping.timer

    tailscale funnel status

## Retirar publicacion DEMO

    sudo tailscale funnel --https=10000 off

No utilizar reset global de Tailscale.

El procedimiento describe el despliegue realizado.
No acredita una instalacion en una segunda maquina.
