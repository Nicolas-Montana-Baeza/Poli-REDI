# Arquitectura operacional AS-IS

## Contexto

Usuarios, administradores y visitantes acceden a
Poli-REDI mediante navegador.

Microsoft Entra ID proporciona autenticacion.

## Contenedores

    Navegador
        |
        HTTPS
        |
    Tailscale Funnel
        |
    Caddy + Vue R10-TS
        |
    API Go R9
        |
        +-- PostgreSQL 16 R5
        |
        +-- AdminExecutor R9
                |
                +-- PostgreSQL 16 R5

    systemd timer
        |
    Housekeeping R9
        |
    PostgreSQL 16 R5

## Infraestructura

- Red bridge independiente.
- API, Executor y PostgreSQL en un pod dedicado.
- Caddy escucha en loopback del host.
- PostgreSQL utiliza volumen persistente exclusivo.
- Executor escucha en loopback del pod.
- Housekeeping se ejecuta como contenedor efimero.
- Tailscale Funnel publica HTTPS en el puerto 10000.
- La publicacion anterior permanece independiente.

## Seguridad

- Autenticacion de desarrollo deshabilitada.
- Separacion de privilegios PostgreSQL SEC-006.
- TLS 1.3 y certificados internos exclusivos.
- OBO mediante aplicacion Entra existente.
- Credencial OBO compartida por decision del operador.
- Datos iniciales sinteticos.
