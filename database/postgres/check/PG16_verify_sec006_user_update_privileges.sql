-- SEC-006 S5D4A: comprobacion de permisos.
-- Ejecutar solo en PostgreSQL 16 efimero.

BEGIN;

DO $check$
DECLARE
    col text;
BEGIN
    IF has_table_privilege(
        'poliredi_app', 'public.users', 'UPDATE'
    ) THEN
        RAISE EXCEPTION 'SEC006: UPDATE general permitido';
    END IF;

    FOREACH col IN ARRAY ARRAY[
        'is_admin', 'is_blocked', 'tenant_id',
        'entra_oid', 'email', 'full_name'
    ] LOOP
        IF has_column_privilege(
            'poliredi_app', 'public.users', col, 'UPDATE'
        ) THEN
            RAISE EXCEPTION
                'SEC006: UPDATE prohibido en %', col;
        END IF;
    END LOOP;

    IF NOT has_column_privilege(
        'poliredi_app', 'public.users', 'rut', 'UPDATE'
    ) OR NOT has_column_privilege(
        'poliredi_app', 'public.users', 'updated_at', 'UPDATE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: permisos ordinarios insuficientes';
    END IF;
END
$check$;

SET LOCAL ROLE poliredi_app;

DO $test$
DECLARE
    col text;
BEGIN
    -- Debe conservar la capacidad de bloquear una fila.
    PERFORM id
    FROM public.users
    WHERE email = 'usuario@poliredi.local'
    FOR UPDATE;

    -- La actualizacion ordinaria debe funcionar.
    UPDATE public.users
    SET rut = '98765432-1',
        updated_at = CURRENT_TIMESTAMP
    WHERE email = 'usuario@poliredi.local';

    -- Ninguna columna privilegiada admite UPDATE directo.
    BEGIN
        UPDATE public.users
        SET is_admin = true
        WHERE email = 'usuario@poliredi.local';

        RAISE EXCEPTION
            'SEC006: UPDATE is_admin permitido';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;

    BEGIN
        UPDATE public.users
        SET is_blocked = true
        WHERE email = 'usuario@poliredi.local';

        RAISE EXCEPTION
            'SEC006: UPDATE is_blocked permitido';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;

    BEGIN
        UPDATE public.users
        SET tenant_id =
            'a1234567-1234-1234-1234-123456789abc'
        WHERE email = 'usuario@poliredi.local';

        RAISE EXCEPTION
            'SEC006: UPDATE tenant_id permitido';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;
END
$test$;

RESET ROLE;
ROLLBACK;
