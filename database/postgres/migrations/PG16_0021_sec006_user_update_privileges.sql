-- SEC-006 S5D4A: restriccion de UPDATE sobre users.
-- Solo habilitar en entornos de prueba hasta adaptar
-- la administracion de roles y bloqueos.

BEGIN;

REVOKE UPDATE ON TABLE public.users
FROM poliredi_app;

GRANT UPDATE (rut, updated_at)
ON TABLE public.users
TO poliredi_app;

COMMIT;
