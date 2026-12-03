# Procedimiento de recuperación

## 1. Contención

Suspender compilaciones y tareas periódicas.
Recuperar capacidad física del anfitrión.

## 2. Protección de datos

Rescatar respaldos lógicos y modificaciones pendientes.
Detener WSL.
Copiar el VHDX y verificar SHA-256.

## 3. Recuperación EXT4

Utilizar una distribución Linux auxiliar.
Adjuntar el disco original mediante wsl --mount --vhd --bare.
Identificar el dispositivo por UUID.
Confirmar que no esté montado.

Ejecutar e2fsck -f -p y posteriormente e2fsck -f -n.

Separar el dispositivo antes de iniciar Debian.

## 4. Validación

Comprobar escritura persistente, ejecutables, paquetes,
integridad Git y almacenamiento Podman.

Generar respaldos independientes de código y bases de datos.
Restaurar las bases en contenedores temporales aislados.

## 5. Recuperación de capacidad

Eliminar exclusivamente imágenes no etiquetadas,
sin contenedores asociados y consideradas prescindibles.

Preservar imágenes versionadas, contenedores y volúmenes.

Ejecutar TRIM, detener WSL y compactar el VHDX original.

## 6. Restablecimiento

Iniciar infraestructura publicada y RC.
Validar API directa, proxy Caddy, frontend y PostgreSQL.
Comprobar conexiones TLS de los principales SEC006.

## Restricciones

No ejecutar fsck sobre un sistema montado.
No eliminar volúmenes PostgreSQL.
No ejecutar limpieza global indiscriminada.
No eliminar el respaldo completo durante la recuperación.
