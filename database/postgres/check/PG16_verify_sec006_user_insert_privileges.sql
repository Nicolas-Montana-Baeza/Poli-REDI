-- SEC-006 S5D3: permisos de alta de usuarios.
-- Solo PostgreSQL efimero.
BEGIN;

DO $check$
BEGIN
    IF has_table_privilege(
        'poliredi_app',
        'public.users',
        'DELETE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: runtime puede borrar usuarios';
    END IF;

    IF has_column_privilege(
        'poliredi_app',
        'public.users',
        'is_admin',
        'INSERT'
    ) OR has_column_privilege(
        'poliredi_app',
        'public.users',
        'is_blocked',
        'INSERT'
    ) THEN
        RAISE EXCEPTION
            'SEC006: runtime puede crear usuarios privilegiados';
    END IF;

    IF NOT has_column_privilege(
        'poliredi_app',
        'public.users',
        'email',
        'INSERT'
    ) OR NOT has_column_privilege(
        'poliredi_app',
        'public.users',
        'full_name',
        'INSERT'
    ) OR NOT has_column_privilege(
        'poliredi_app',
        'public.users',
        'tenant_id',
        'INSERT'
    ) OR NOT has_column_privilege(
        'poliredi_app',
        'public.users',
        'entra_oid',
        'INSERT'
    ) THEN
        RAISE EXCEPTION
            'SEC006: faltan permisos para altas normales';
    END IF;
END
$check$;

SET LOCAL ROLE poliredi_app;

DO $test$
DECLARE
    created_admin boolean;
    created_blocked boolean;
BEGIN
    INSERT INTO public.users (
        email,
        full_name
    )
    VALUES (
        'sec006-s5d3-normal@example.invalid',
        'Usuario normal S5D3'
    )
    RETURNING is_admin, is_blocked
    INTO created_admin, created_blocked;

    IF created_admin OR created_blocked THEN
        RAISE EXCEPTION
            'SEC006: cuenta nueva con privilegios';
    END IF;

    BEGIN
        INSERT INTO public.users (
            email, full_name, is_admin
        )
        VALUES (
            'sec006-s5d3-admin@example.invalid',
            'Administrador falso',
            true
        );

        RAISE EXCEPTION
            'SEC006: INSERT administrador aceptado';
    EXCEPTION
        WHEN insufficient_privilege THEN NULL;
    END;

    BEGIN
        INSERT INTO public.users (
            email, full_name, is_blocked
        )
        VALUES (
            'sec006-s5d3-unblocked@example.invalid',
            'Usuario falso',
            false
        );

        RAISE EXCEPTION
            'SEC006: INSERT sobre is_blocked aceptado';
    EXCEPTION
        WHEN insufficient_privilege THEN NULL;
    END;

    BEGIN
        DELETE FROM public.users
        WHERE email =
            'sec006-s5d3-normal@example.invalid';

        RAISE EXCEPTION
            'SEC006: DELETE directo aceptado';
    EXCEPTION
        WHEN insufficient_privilege THEN NULL;
    END;
END
$test$;

RESET ROLE;
ROLLBACK;
