# Infraestructura RC endurecido

Plantillas derivadas de la configuracion operacional
del candidato poliredi-mvp4-sec-rc.

Puertos locales:
- Frontend: 15176.
- API directa: 18086.

Volumen: poliredi-mvp4-sec-rc-data.

Antes de instalar:
- Resolver marcadores de EnvironmentFile.
- Aprovisionar y verificar referencias de secretos.
- Instalar operations/wait-ready.sh.
- Crear el directorio privado de logs.
- Verificar identificadores del manifiesto OCI.
- Revisar archivos con el generador Quadlet.
- Validar dependencias con systemd-analyze verify.
- Restaurar una base autorizada antes de iniciar la API.

Estas plantillas normalizadas requieren validacion
independiente antes de utilizarlas en otro entorno.

No habilitan el despliegue institucional.
