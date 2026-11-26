-- SEC-006 E3B3C7A
-- Verificar propietarios restringidos despues de PG16_0025.
-- Solo ejecutar en PostgreSQL efimero preparado.
-- No modifica objetos ni datos.

BEGIN TRANSACTION READ ONLY;

DO $verify$
DECLARE
    role_name text;
    signature text;
    expected_owner text;
    actual_owner text;
    is_definer boolean;
BEGIN
    -- Los propietarios no pueden iniciar sesion ni ser superusuarios.
    FOREACH role_name IN ARRAY ARRAY[
        'poliredi_sec006_identity_owner',
        'poliredi_sec006_admin_owner'
    ]
    LOOP
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_roles
            WHERE rolname = role_name
              AND NOT rolcanlogin
              AND NOT rolsuper
              AND NOT rolcreatedb
              AND NOT rolcreaterole
              AND NOT rolreplication
              AND NOT rolbypassrls
              AND NOT rolinherit
        ) THEN
            RAISE EXCEPTION
                'SEC006: propietario inseguro: %', role_name;
        END IF;
    END LOOP;

    -- Comprobar las cinco firmas exactas.
    FOR signature, expected_owner IN
        SELECT v.signature, v.owner_name
        FROM (VALUES
            (
                'public.sec006_apply_historical_identity_link(integer,integer,text)',
                'poliredi_sec006_identity_owner'
            ),
            (
                'public.sec006_change_admin_role(integer,integer,boolean,text)',
                'poliredi_sec006_admin_owner'
            ),
            (
                'public.sec006_change_admin_access(integer,integer,boolean,text)',
                'poliredi_sec006_admin_owner'
            ),
            (
                'public.sec006_change_admin_role_snapshot(integer,integer,boolean,text)',
                'poliredi_sec006_admin_owner'
            ),
            (
                'public.sec006_change_admin_access_snapshot(integer,integer,boolean,text)',
                'poliredi_sec006_admin_owner'
            )
        ) AS v(signature, owner_name)
    LOOP
        SELECT
            pg_catalog.pg_get_userbyid(p.proowner),
            p.prosecdef
        INTO actual_owner, is_definer
        FROM pg_catalog.pg_proc p
        WHERE p.oid =
            pg_catalog.to_regprocedure(signature);

        IF NOT FOUND
           OR actual_owner IS DISTINCT FROM expected_owner
           OR is_definer IS DISTINCT FROM true
        THEN
            RAISE EXCEPTION
                'SEC006: propietario o SECURITY DEFINER incorrecto: %',
                signature;
        END IF;
    END LOOP;

    -- La API nunca puede asumir los propietarios restringidos.
    IF pg_has_role(
        'poliredi_app',
        'poliredi_sec006_identity_owner',
        'MEMBER'
    ) OR pg_has_role(
        'poliredi_app',
        'poliredi_sec006_admin_owner',
        'MEMBER'
    ) THEN
        RAISE EXCEPTION
            'SEC006: API pertenece a un propietario privilegiado';
    END IF;

    -- El ejecutor administrativo no asume el propietario
    -- ni el operador de identidad.
    IF pg_has_role(
        'poliredi_admin_executor',
        'poliredi_identity_operator',
        'MEMBER'
    ) OR pg_has_role(
        'poliredi_admin_executor',
        'poliredi_sec006_identity_owner',
        'MEMBER'
    ) THEN
        RAISE EXCEPTION
            'SEC006: ejecutor puede asumir identidad';
    END IF;

    -- La API no puede ejecutar la vinculacion controlada.
    IF has_function_privilege(
        'poliredi_app',
        'public.sec006_apply_historical_identity_link(integer,integer,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: API puede vincular identidad';
    END IF;

    -- El operador institucional conserva el permiso previsto.
    IF NOT has_function_privilege(
        'poliredi_identity_operator',
        'public.sec006_apply_historical_identity_link(integer,integer,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: operador de identidad sin EXECUTE';
    END IF;

    -- La API no puede actualizar los cuatro campos sensibles.
    IF has_column_privilege(
        'poliredi_app', 'public.users', 'tenant_id', 'UPDATE'
    ) OR has_column_privilege(
        'poliredi_app', 'public.users', 'entra_oid', 'UPDATE'
    ) OR has_column_privilege(
        'poliredi_app', 'public.users', 'is_admin', 'UPDATE'
    ) OR has_column_privilege(
        'poliredi_app', 'public.users', 'is_blocked', 'UPDATE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: API conserva UPDATE privilegiado';
    END IF;
END
$verify$;

ROLLBACK;
