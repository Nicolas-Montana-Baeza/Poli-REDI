# Recetas de construccion de seguridad

Recetas archivadas de los incrementos R4-R8.

## Caddy

R4 deriva de la imagen upstream auditada e incorpora el frontend.
R6, R7 y R8 reemplazan el ejecutable mediante compilaciones Go.

Cada directorio contiene su modulo Go cuando corresponde.
Compilar con Go 1.27.4, CGO_ENABLED=0, -mod=readonly,
-trimpath y -buildvcs=false.

Las recetas requieren los binarios compilados en su contexto.

## PostgreSQL

R4 actualiza paquetes Alpine.
R5 conserva el motor y sustituye gosu por una recompilacion.

Repositorio upstream: https://github.com/tianon/gosu
Commit: consultar postgres-r5/gosu-source-commit.txt.

Compilar con Go 1.26.11, CGO_ENABLED=0, -mod=readonly,
-trimpath y -buildvcs=false.

Aplicar el parche de dependencias a la revision identificada.

## Limites

No contiene secretos, certificados privados, bases de datos,
binarios compilados ni archivos OCI.

Estas recetas son evidencia de construccion y punto de partida
para automatizar el procedimiento reproducible.
No son instrucciones de despliegue automatico.
