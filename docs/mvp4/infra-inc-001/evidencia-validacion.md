# Evidencia de validación

| Control | Resultado |
|---|---|
| Copia completa VHDX | PASS |
| Comparación SHA-256 del VHDX | PASS |
| Comprobación e2fsck | EXIT 0 |
| Escritura persistente EXT4 | PASS |
| Verificación de paquetes afectados | PASS |
| Integridad Git | PASS |
| Cinco commits locales recuperados | PASS |
| Bundle Git independiente | PASS |
| Archivos sin seguimiento respaldados | PASS |
| Cambios de seguridad recuperados | 3/3 |
| Configuraciones respaldadas | PASS |
| Restauración PostgreSQL publicado | 24/24 tablas |
| Restauración PostgreSQL RC | 28/28 tablas |
| Comparación de contenido SHA-256 | PASS |
| Atributos de roles y membresías RC | PASS |
| Imágenes OCI eliminadas | 174 |
| Contenedores preservados durante limpieza | 20/20 |
| Volúmenes preservados durante limpieza | 21/21 |
| Espacio recuperado en EXT4 | 10,53 GiB |
| Espacio físico posterior a compactación | Aproximadamente 25 GiB |
| API publicada | HTTP PASS |
| API RC directa | HTTP PASS |
| Proxy Caddy RC | HTTP PASS |
| Frontend RC | HTTP PASS |
| Conexión PostgreSQL de API | TLS 1.3 |
| Conexión PostgreSQL de AdminExecutor | TLS 1.3 |

## Hallazgos del procedimiento

La restauración inicial del RC falló porque el superusuario
inicial del entorno temporal no reproducía la identidad
del otorgante de permisos SEC006.

La restauración corregida preservó esa identidad y permitió
comparar los atributos seleccionados y membresías.

## Límites de aceptación

La comparación de tablas no certifica todos los objetos
ni propiedades posibles de PostgreSQL.

Las contraseñas no forman parte de la comparación de roles.

Las pruebas HTTP de salud no reemplazan una regresión
funcional integral ni una nueva operación OBO real.

La remediación de vulnerabilidades permanece pendiente.

Los respaldos y evidencias originales se conservan
fuera del repositorio por razones de confidencialidad.
