-- SEC-006 S5D4B1: escenarios negativos.
-- Solo PostgreSQL 16 efimero.
-- Sin modificaciones permanentes.

BEGIN ISOLATION LEVEL SERIALIZABLE;

DO $tests$
DECLARE
    actor_id integer;
    blocked_actor_id integer;
    outsider_id integer;
    target_id integer;
    blocked_target_id integer;
    old_role_audits integer;
    old_access_audits integer;
    new_role_audits integer;
    new_access_audits integer;
BEGIN
    SELECT id INTO STRICT actor_id
    FROM public.users
    WHERE email = 'sec006-s5c-actor@example.invalid';

    SELECT id INTO STRICT blocked_actor_id
    FROM public.users
    WHERE email = 'sec006-s5c-blocked-approver@example.invalid';

    SELECT id INTO STRICT outsider_id
    FROM public.users
    WHERE email = 'sec006-s5c-outsider@example.invalid';

    SELECT id INTO STRICT target_id
    FROM public.users
    WHERE email = 'sec006-s5c-unrelated@example.invalid';

    SELECT id INTO STRICT blocked_target_id
    FROM public.users
    WHERE email = 'sec006-s5c-ok@example.invalid';

    SELECT count(*) INTO old_role_audits
    FROM public.user_role_audit
    WHERE target_user_id = target_id;

    SELECT count(*) INTO old_access_audits
    FROM public.user_access_audit
    WHERE target_user_id = target_id;

    -- 1. Un usuario sin rol admin no puede promover.
    BEGIN
        PERFORM public.sec006_change_admin_role(
            outsider_id, target_id, true,
            'Intento no autorizado'
        );
        RAISE EXCEPTION 'SEC006: promocion sin admin aceptada';
    EXCEPTION WHEN SQLSTATE 'P0721' THEN NULL;
    END;

    -- 2. Un administrador bloqueado no puede promover.
    BEGIN
        PERFORM public.sec006_change_admin_role(
            blocked_actor_id, target_id, true,
            'Administrador bloqueado'
        );
        RAISE EXCEPTION 'SEC006: admin bloqueado aceptado';
    EXCEPTION WHEN SQLSTATE 'P0721' THEN NULL;
    END;

    -- 3. No puede promoverse una cuenta bloqueada.
    BEGIN
        PERFORM public.sec006_change_admin_role(
            actor_id, blocked_target_id, true,
            'Cuenta bloqueada'
        );
        RAISE EXCEPTION 'SEC006: promocion bloqueada aceptada';
    EXCEPTION WHEN SQLSTATE 'P0724' THEN NULL;
    END;

    -- 4. No se puede repetir un rol sin cambios.
    BEGIN
        PERFORM public.sec006_change_admin_role(
            actor_id, target_id, false,
            'Rol sin cambios'
        );
        RAISE EXCEPTION 'SEC006: rol repetido aceptado';
    EXCEPTION WHEN SQLSTATE 'P0723' THEN NULL;
    END;

    -- 5. Un usuario sin admin no puede bloquear.
    BEGIN
        PERFORM public.sec006_change_admin_access(
            outsider_id, target_id, true,
            'Intento no autorizado'
        );
        RAISE EXCEPTION 'SEC006: bloqueo sin admin aceptado';
    EXCEPTION WHEN SQLSTATE 'P0731' THEN NULL;
    END;

    -- 6. Un administrador bloqueado no puede bloquear.
    BEGIN
        PERFORM public.sec006_change_admin_access(
            blocked_actor_id, target_id, true,
            'Administrador bloqueado'
        );
        RAISE EXCEPTION 'SEC006: bloqueo por admin bloqueado';
    EXCEPTION WHEN SQLSTATE 'P0731' THEN NULL;
    END;

    -- 7. No puede repetirse un estado de bloqueo.
    BEGIN
        PERFORM public.sec006_change_admin_access(
            actor_id, target_id, false,
            'Bloqueo sin cambios'
        );
        RAISE EXCEPTION 'SEC006: bloqueo repetido aceptado';
    EXCEPTION WHEN SQLSTATE 'P0733' THEN NULL;
    END;

    -- 8. No se admiten destinos inexistentes.
    BEGIN
        PERFORM public.sec006_change_admin_role(
            actor_id, 2147483647, true,
            'Destino inexistente'
        );
        RAISE EXCEPTION 'SEC006: destino inexistente aceptado';
    EXCEPTION WHEN SQLSTATE 'P0722' THEN NULL;
    END;

    BEGIN
        PERFORM public.sec006_change_admin_access(
            actor_id, 2147483647, true,
            'Destino inexistente'
        );
        RAISE EXCEPTION 'SEC006: bloqueo sin destino aceptado';
    EXCEPTION WHEN SQLSTATE 'P0732' THEN NULL;
    END;

    -- 9. No se permiten operaciones sobre uno mismo.
    BEGIN
        PERFORM public.sec006_change_admin_role(
            actor_id, actor_id, false,
            'Cambio propio'
        );
        RAISE EXCEPTION 'SEC006: cambio propio aceptado';
    EXCEPTION WHEN SQLSTATE 'P0720' THEN NULL;
    END;

    -- 10. No debe quedar ninguna auditoria adicional.
    SELECT count(*) INTO new_role_audits
    FROM public.user_role_audit
    WHERE target_user_id = target_id;

    SELECT count(*) INTO new_access_audits
    FROM public.user_access_audit
    WHERE target_user_id = target_id;

    IF old_role_audits <> new_role_audits
       OR old_access_audits <> new_access_audits
    THEN
        RAISE EXCEPTION
            'SEC006: operaciones rechazadas generaron auditoria';
    END IF;

    -- El destino no debe haber cambiado.
    IF NOT EXISTS (
        SELECT 1 FROM public.users
        WHERE id = target_id
          AND is_admin = false
          AND is_blocked = false
    ) THEN
        RAISE EXCEPTION
            'SEC006: usuario alterado por operacion rechazada';
    END IF;

    RAISE NOTICE
        'SEC-006 S5D4B1 NEGATIVOS: PASS';
END
$tests$;

ROLLBACK;
