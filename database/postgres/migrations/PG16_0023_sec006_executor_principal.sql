-- SEC-006 S5D4B2E1: principal administrativo aislado.
-- Sin LOGIN, password ni credenciales de produccion.
BEGIN;

DO $create$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM pg_roles
        WHERE rolname = 'poliredi_admin_executor'
    ) THEN
        RAISE EXCEPTION
            'SEC006: rol ejecutor ya existe; revisar antes de continuar';
    END IF;

    CREATE ROLE poliredi_admin_executor
        NOLOGIN NOINHERIT
        NOSUPERUSER NOCREATEDB NOCREATEROLE
        NOREPLICATION NOBYPASSRLS;
END
$create$;

-- Lectura estrictamente necesaria para identificar al actor.
GRANT USAGE ON SCHEMA public
TO poliredi_admin_executor;

GRANT SELECT (
    id,
    tenant_id,
    entra_oid,
    is_admin,
    is_blocked
)
ON public.users
TO poliredi_admin_executor;

-- Las funciones administrativas solo pueden utilizarse
-- despues de asumir explicitamente el rol operador.
GRANT poliredi_admin_operator
TO poliredi_admin_executor
WITH ADMIN FALSE, INHERIT FALSE, SET TRUE;

COMMIT;
