# Poli-REDI MVP4: candidato endurecido

Estado: candidato operacional bajo revision final.

Composicion:
- API R9.
- AdminExecutor R9.
- Housekeeping R9.
- PostgreSQL R5.
- Caddy R8 con frontend RC15176.

La evidencia registra una reduccion historica de 690 a
3 hallazgos Trivy (99,57%).

El escaneo actualizado del 2026-12-03 conserva tres
hallazgos en go-jose/v3: uno HIGH y dos MEDIUM.

La ausencia de correccion reportada no equivale a
inexistencia de vulnerabilidad o de exposicion.

Los archivos CycloneDX son inventarios de componentes.
La auditoria de vulnerabilidades se conserva por separado.

Los SBOM de imagenes no sustituyen el inventario npm
del frontend. Se incluyen ambos.

Los respaldos OCI y de bases de datos permanecen fuera
del repositorio. Los hashes permiten verificar los
artefactos exactos preservados.

Los secretos, tokens, certificados privados y datos
de usuarios no forman parte de la documentacion publicable.

## Alcance de la evidencia publicada

Los SBOM y registros que contenian rutas personales
fueron normalizados antes de incorporarlos al repositorio.

Los originales y sus manifiestos de integridad
permanecen en el almacenamiento privado de evidencias.

Los seis SBOM inventarian 431 componentes acumulados,
incluyendo posibles repeticiones entre artefactos.

221 registros no incluyen metadatos de licencia.
El inventario no constituye certificacion legal
ni revision integral de obligaciones de distribucion.

El candidato es local y utiliza temporalmente
referencias a secretos y certificados del RC anterior.

Los respaldos OCI locales no constituyen por si solos
una copia de seguridad en un medio fisico independiente.
