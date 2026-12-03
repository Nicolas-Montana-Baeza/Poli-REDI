# Análisis causal

## Causa inmediata observada

Agotamiento del almacenamiento físico del anfitrión Windows.

El volumen C: reportó cero bytes disponibles.

## Evidencias

- Errores de entrada/salida en ejecutables del sistema.
- Estado emergency_ro de EXT4.
- Imposibilidad de escritura en storage.lock de Podman.
- Fallos de resolución del usuario Linux desde WSL.

## Factores contribuyentes

- Acumulación de imágenes y capas intermedias OCI.
- Entornos de laboratorio coexistentes.
- Construcciones sucesivas sin presupuesto de almacenamiento.
- Ausencia de un control preventivo suficiente del disco físico.
- Diferencia entre capacidad virtual y física del almacenamiento.

## Limitaciones

No se estableció mediante análisis forense la secuencia
exacta de los errores internos del almacenamiento.

e2fsck terminó con código cero y no reportó inconsistencias
estructurales en la comprobación final.

No corresponde afirmar que existió daño físico del SSD
ni corrupción permanente de archivos.
