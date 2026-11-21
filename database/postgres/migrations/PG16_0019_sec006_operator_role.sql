-- SEC-006 S5D2: separar la vinculación del rol runtime.
-- No habilitar acceso institucional sin un procedimiento aprobado.

BEGIN;

DO $role$
DECLARE
    existing record;
BEGIN
    SELECT rolcanlogin, rolsuper, rolcreatedb, rolcreaterole
    INTO existing
    FROM pg_roles
    WHERE rolname = 'poliredi_identity_operator';

    IF NOT FOUND THEN
        CREATE ROLE poliredi_identity_operator
            NOLOGIN NOINHERIT
            NOSUPERUSER NOCREATEDB NOCREATEROLE
            NOREPLICATION;
    ELSIF existing.rolcanlogin
       OR existing.rolsuper
       OR existing.rolcreatedb
       OR existing.rolcreaterole THEN
        RAISE EXCEPTION
            'SEC006: rol operador preexistente inseguro';
    END IF;
END
$role$;

-- La API convencional no puede convertirse en operador.
REVOKE poliredi_identity_operator FROM poliredi_app;

REVOKE EXECUTE ON FUNCTION
    public.sec006_apply_historical_identity_link(
        integer, integer, text
    )
FROM PUBLIC, poliredi_app;

GRANT USAGE ON SCHEMA public
TO poliredi_identity_operator;

GRANT EXECUTE ON FUNCTION
    public.sec006_apply_historical_identity_link(
        integer, integer, text
    )
TO poliredi_identity_operator;

COMMIT;
