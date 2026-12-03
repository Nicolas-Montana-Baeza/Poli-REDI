# Requisitos de transicion operacional MVP4

Estado: procedimiento preliminar, no ejecutado.

## Condiciones previas

1. Formalizar las pruebas manuales Entra y OBO.
2. Aprobar los riesgos residuales.
3. Revisar las obligaciones de licencias aplicables.
4. Obtener autorizacion explicita de despliegue.
5. Verificar espacio, certificados, secretos y artefactos.
6. Definir ventana de intervencion y responsable.
7. Verificar la configuracion del dominio publicado.
8. Validar las URI Entra de dicho dominio.

## Preparacion de datos

El volumen del candidato RC es una copia historica.

No utilizarlo como sustituto directo de la base
publicada, porque podria omitir operaciones posteriores.

Antes de la transicion:

1. Establecer una ventana sin nuevas escrituras.
2. Obtener un respaldo actualizado de la base publicada.
3. Respaldar los roles y la configuracion operacional.
4. Verificar la integridad de los respaldos.
5. Restaurar en un volumen candidato independiente.
6. Aplicar solamente las migraciones pendientes autorizadas.
7. Comparar los datos y validar sus invariantes.
8. Verificar nuevamente las restricciones SEC006.

## Activacion

Usar los artefactos exactos del manifiesto final.

El frontend localhost:15176 es un candidato local.
La configuracion del dominio publicado requiere
su propio artefacto frontend aprobado.

Validar:

- Salud API y frontend.
- Sesiones PostgreSQL TLS.
- Autenticacion y autorizacion.
- Operaciones administrativas OBO.
- Reservas y disponibilidad.
- DISPLAY-001 y privacidad.
- Housekeeping y notificaciones.
- Persistencia de datos.

Conservar el entorno anterior durante la ventana
de aceptacion y no eliminar sus volumenes.

No activar la publicacion externa antes de satisfacer
las condiciones de aceptacion.

Los comandos exactos de cambio de trafico quedan
pendientes de verificar contra la infraestructura
publicada vigente.
