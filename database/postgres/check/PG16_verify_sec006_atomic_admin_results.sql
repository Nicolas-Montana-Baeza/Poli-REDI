-- SEC-006 S5D4B2F2D2A
-- Ejecutar después de PG16_0024 en PostgreSQL efímero.
-- Todos los cambios de esta prueba se revierten.
BEGIN ISOLATION LEVEL SERIALIZABLE;

DO $verify$
DECLARE
    v_actor_id integer;
    v_target_id integer;
    v_role jsonb;
    v_access jsonb;
    v_signature text;
BEGIN
    FOREACH v_signature IN ARRAY ARRAY[
        'public.sec006_change_admin_role_snapshot(integer,integer,boolean,text)',
        'public.sec006_change_admin_access_snapshot(integer,integer,boolean,text)'
    ]
    LOOP
        IF NOT pg_catalog.has_function_privilege(
            'poliredi_admin_operator', v_signature, 'EXECUTE'
        ) THEN
            RAISE EXCEPTION 'SEC006: operador sin permiso';
        END IF;

        IF pg_catalog.has_function_privilege(
            'poliredi_app', v_signature, 'EXECUTE'
        ) THEN
            RAISE EXCEPTION 'SEC006: API publica con privilegios';
        END IF;

        IF pg_catalog.has_function_privilege(
            'poliredi_admin_executor', v_signature, 'EXECUTE'
        ) THEN
            RAISE EXCEPTION 'SEC006: permisos heredados sin SET ROLE';
        END IF;
    END LOOP;

    INSERT INTO public.users (
        email, full_name, is_admin, is_blocked,
        tenant_id, entra_oid
    )
    VALUES (
        'sec006-atomic-actor@example.invalid',
        'SEC006 Atomic Actor',
        true, false,
        'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
        'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb'
    )
    RETURNING id INTO v_actor_id;

    INSERT INTO public.users (
        email, full_name, is_admin, is_blocked,
        tenant_id, entra_oid
    )
    VALUES (
        'sec006-atomic-target@example.invalid',
        'SEC006 Atomic Target',
        false, false,
        'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
        'cccccccc-cccc-4ccc-8ccc-cccccccccccc'
    )
    RETURNING id INTO v_target_id;

    SELECT public.sec006_change_admin_role_snapshot(
        v_actor_id,
        v_target_id,
        true,
        'Promocion atomica de prueba'
    )
    INTO v_role;

    IF (v_role->'user'->>'id')::integer <> v_target_id
       OR v_role->'user'->>'isAdmin' <> 'true'
       OR (v_role->'audit'->>'actorUserId')::integer <> v_actor_id
       OR v_role->'audit'->>'previousIsAdmin' <> 'false'
       OR v_role->'audit'->>'newIsAdmin' <> 'true'
       OR v_role->'audit'->>'reason'
          <> 'Promocion atomica de prueba'
       OR v_role->'audit'->>'changedAt' IS NULL
    THEN
        RAISE EXCEPTION 'SEC006: snapshot de rol invalido';
    END IF;

    SELECT public.sec006_change_admin_access_snapshot(
        v_actor_id,
        v_target_id,
        true,
        'Bloqueo atomico de prueba'
    )
    INTO v_access;

    IF (v_access->'user'->>'id')::integer <> v_target_id
       OR v_access->'user'->>'isBlocked' <> 'true'
       OR (v_access->'audit'->>'actorUserId')::integer <> v_actor_id
       OR v_access->'audit'->>'previousIsBlocked' <> 'false'
       OR v_access->'audit'->>'newIsBlocked' <> 'true'
       OR v_access->'audit'->>'reason'
          <> 'Bloqueo atomico de prueba'
       OR v_access->'audit'->>'changedAt' IS NULL
    THEN
        RAISE EXCEPTION 'SEC006: snapshot de acceso invalido';
    END IF;

    IF (
        SELECT COUNT(*)
        FROM public.user_role_audit
        WHERE target_user_id = v_target_id
    ) <> 1 OR (
        SELECT COUNT(*)
        FROM public.user_access_audit
        WHERE target_user_id = v_target_id
    ) <> 1 THEN
        RAISE EXCEPTION 'SEC006: auditorias inesperadas';
    END IF;
END;
$verify$;

ROLLBACK;

SELECT
    '=== SEC-006 S5D4B2F2D2A: SQL ATOMICO PASS ==='
    AS result;
