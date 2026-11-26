-- SEC-006 S5D4B1: operador administrativo.
-- Solo PostgreSQL 16 efimero.
-- Las modificaciones se revierten.

BEGIN ISOLATION LEVEL SERIALIZABLE;

DO $check$
BEGIN
    IF pg_has_role(
        'poliredi_app',
        'poliredi_admin_operator',
        'MEMBER'
    ) THEN
        RAISE EXCEPTION
            'SEC006: API pertenece al operador';
    END IF;

    IF has_function_privilege(
        'poliredi_app',
        'public.sec006_change_admin_role(integer,integer,boolean,text)',
        'EXECUTE'
    ) OR has_function_privilege(
        'poliredi_app',
        'public.sec006_change_admin_access(integer,integer,boolean,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: API puede ejecutar funciones administrativas';
    END IF;

    IF NOT has_function_privilege(
        'poliredi_admin_operator',
        'public.sec006_change_admin_role(integer,integer,boolean,text)',
        'EXECUTE'
    ) OR NOT has_function_privilege(
        'poliredi_admin_operator',
        'public.sec006_change_admin_access(integer,integer,boolean,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: operador carece de funciones';
    END IF;

    IF EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_admin_operator'
          AND (
              rolcanlogin
              OR rolsuper
              OR rolcreatedb
              OR rolcreaterole
              OR rolbypassrls
          )
    ) THEN
        RAISE EXCEPTION
            'SEC006: rol operador inseguro';
    END IF;

    IF has_table_privilege(
        'poliredi_app',
        'public.user_role_audit',
        'INSERT'
    ) OR has_table_privilege(
        'poliredi_app',
        'public.user_access_audit',
        'INSERT'
    ) THEN
        RAISE EXCEPTION
            'SEC006: auditoria administrativa escribible por runtime';
    END IF;
END
$check$;

SELECT
    (
        SELECT id
        FROM public.users
        WHERE email = 'sec006-s5c-actor@example.invalid'
    ) AS actor_id,
    (
        SELECT id
        FROM public.users
        WHERE email = 'sec006-s5c-unrelated@example.invalid'
    ) AS target_id
\gset sec006_

SET LOCAL ROLE poliredi_admin_operator;

SELECT public.sec006_change_admin_role(
    :'sec006_actor_id'::integer,
    :'sec006_target_id'::integer,
    true,
    'Promocion administrativa de prueba'::text
);

SELECT public.sec006_change_admin_access(
    :'sec006_actor_id'::integer,
    :'sec006_target_id'::integer,
    true,
    'Bloqueo administrativo de prueba'::text
);

RESET ROLE;

DO $verify$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM public.users
        WHERE email =
            'sec006-s5c-unrelated@example.invalid'
          AND is_admin
          AND is_blocked
    ) THEN
        RAISE EXCEPTION
            'SEC006: estado administrativo incorrecto';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM public.user_role_audit a
        JOIN public.users u
          ON u.id = a.target_user_id
        WHERE u.email =
            'sec006-s5c-unrelated@example.invalid'
          AND a.previous_is_admin = false
          AND a.new_is_admin = true
    ) THEN
        RAISE EXCEPTION
            'SEC006: falta auditoria de rol';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM public.user_access_audit a
        JOIN public.users u
          ON u.id = a.target_user_id
        WHERE u.email =
            'sec006-s5c-unrelated@example.invalid'
          AND a.previous_is_blocked = false
          AND a.new_is_blocked = true
    ) THEN
        RAISE EXCEPTION
            'SEC006: falta auditoria de bloqueo';
    END IF;

    RAISE NOTICE
        'SEC-006 S5D4B1 OPERADOR: PASS';
END
$verify$;

ROLLBACK;
