-- SEC-006 S5D4B1: operaciones administrativas aisladas.
-- SOLO entorno efimero hasta adaptar los repositorios Go.
BEGIN;

DO $role$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_admin_operator'
    ) THEN
        EXECUTE 'CREATE ROLE poliredi_admin_operator NOLOGIN NOINHERIT NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION';
    ELSIF EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_admin_operator'
          AND (rolcanlogin OR rolsuper OR rolinherit
               OR rolcreatedb OR rolcreaterole
               OR rolbypassrls)
    ) THEN
        RAISE EXCEPTION 'SEC006: operador administrativo inseguro';
    END IF;
END
$role$;

REVOKE poliredi_admin_operator FROM poliredi_app;

GRANT USAGE ON SCHEMA public TO poliredi_admin_operator;

CREATE OR REPLACE FUNCTION public.sec006_change_admin_role(
    p_actor integer,
    p_target integer,
    p_new_admin boolean,
    p_reason text
)
RETURNS bigint
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
    subject record;
    actor_found boolean := false;
    target_found boolean := false;
    actor_allowed boolean := false;
    target_admin boolean;
    target_blocked boolean;
    active_admins integer;
    audit_id bigint;
    clean_reason text := btrim(coalesce(p_reason, ''));
BEGIN
    IF p_actor IS NULL OR p_target IS NULL
       OR p_actor <= 0 OR p_target <= 0
       OR p_actor = p_target
       OR p_new_admin IS NULL
       OR char_length(clean_reason) NOT BETWEEN 5 AND 500
    THEN
        RAISE EXCEPTION USING ERRCODE = 'P0720',
            MESSAGE = 'SEC006: solicitud administrativa invalida';
    END IF;

    IF current_setting('transaction_isolation') <> 'serializable' THEN
        RAISE EXCEPTION USING ERRCODE = 'P0726',
            MESSAGE = 'SEC006: se requiere transaccion serializable';
    END IF;

    FOR subject IN
        SELECT id, is_admin, is_blocked
        FROM public.users
        WHERE id IN (p_actor, p_target)
        ORDER BY id
        FOR UPDATE
    LOOP
        IF subject.id = p_actor THEN
            actor_found := true;
            actor_allowed := subject.is_admin
                AND NOT subject.is_blocked;
        ELSE
            target_found := true;
            target_admin := subject.is_admin;
            target_blocked := subject.is_blocked;
        END IF;
    END LOOP;

    IF NOT actor_found OR NOT actor_allowed THEN
        RAISE EXCEPTION USING ERRCODE = 'P0721',
            MESSAGE = 'SEC006: administrador no autorizado';
    END IF;

    IF NOT target_found THEN
        RAISE EXCEPTION USING ERRCODE = 'P0722',
            MESSAGE = 'SEC006: usuario inexistente';
    END IF;

    IF target_admin = p_new_admin THEN
        RAISE EXCEPTION USING ERRCODE = 'P0723',
            MESSAGE = 'SEC006: rol sin cambios';
    END IF;

    IF p_new_admin AND target_blocked THEN
        RAISE EXCEPTION USING ERRCODE = 'P0724',
            MESSAGE = 'SEC006: cuenta bloqueada';
    END IF;

    IF target_admin AND NOT p_new_admin
       AND NOT target_blocked THEN
        SELECT count(*) INTO active_admins
        FROM public.users
        WHERE is_admin AND NOT is_blocked;

        IF active_admins <= 1 THEN
            RAISE EXCEPTION USING ERRCODE = 'P0725',
                MESSAGE = 'SEC006: ultimo administrador';
        END IF;
    END IF;

    UPDATE public.users
    SET is_admin = p_new_admin
    WHERE id = p_target;

    INSERT INTO public.user_role_audit (
        target_user_id, actor_user_id,
        previous_is_admin, new_is_admin, reason
    )
    VALUES (
        p_target, p_actor,
        target_admin,
        p_new_admin, clean_reason
    )
    RETURNING id INTO audit_id;

    RETURN audit_id;
END
$function$;

CREATE OR REPLACE FUNCTION public.sec006_change_admin_access(
    p_actor integer,
    p_target integer,
    p_new_blocked boolean,
    p_reason text
)
RETURNS bigint
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
    subject record;
    actor_found boolean := false;
    target_found boolean := false;
    actor_allowed boolean := false;
    target_admin boolean;
    target_blocked boolean;
    active_admins integer;
    audit_id bigint;
    clean_reason text := btrim(coalesce(p_reason, ''));
BEGIN
    IF p_actor IS NULL OR p_target IS NULL
       OR p_actor <= 0 OR p_target <= 0
       OR p_actor = p_target
       OR p_new_blocked IS NULL
       OR char_length(clean_reason) NOT BETWEEN 5 AND 500
    THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0730',
            MESSAGE = 'SEC006: solicitud de acceso invalida';
    END IF;

    IF current_setting('transaction_isolation') <> 'serializable' THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0736',
            MESSAGE = 'SEC006: se requiere transaccion serializable';
    END IF;

    FOR subject IN
        SELECT id, is_admin, is_blocked
        FROM public.users
        WHERE id IN (p_actor, p_target)
        ORDER BY id
        FOR UPDATE
    LOOP
        IF subject.id = p_actor THEN
            actor_found := true;
            actor_allowed := subject.is_admin
                AND NOT subject.is_blocked;
        ELSE
            target_found := true;
            target_admin := subject.is_admin;
            target_blocked := subject.is_blocked;
        END IF;
    END LOOP;

    IF NOT actor_found OR NOT actor_allowed THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0731',
            MESSAGE = 'SEC006: administrador no autorizado';
    END IF;

    IF NOT target_found THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0732',
            MESSAGE = 'SEC006: usuario inexistente';
    END IF;

    IF target_blocked = p_new_blocked THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0733',
            MESSAGE = 'SEC006: bloqueo sin cambios';
    END IF;

    IF target_admin AND p_new_blocked THEN
        SELECT count(*) INTO active_admins
        FROM public.users
        WHERE is_admin AND NOT is_blocked;

        IF active_admins <= 1 THEN
            RAISE EXCEPTION USING
                ERRCODE = 'P0735',
                MESSAGE = 'SEC006: ultimo administrador';
        END IF;
    END IF;

    UPDATE public.users
    SET is_blocked = p_new_blocked
    WHERE id = p_target;

    INSERT INTO public.user_access_audit (
        target_user_id,
        actor_user_id,
        previous_is_blocked,
        new_is_blocked,
        reason
    )
    VALUES (
        p_target,
        p_actor,
        target_blocked,
        p_new_blocked,
        clean_reason
    )
    RETURNING id INTO audit_id;

    RETURN audit_id;
END
$function$;

REVOKE ALL ON FUNCTION
    public.sec006_change_admin_role(integer, integer, boolean, text)
FROM PUBLIC, poliredi_app;

REVOKE ALL ON FUNCTION
    public.sec006_change_admin_access(integer, integer, boolean, text)
FROM PUBLIC, poliredi_app;

GRANT EXECUTE ON FUNCTION
    public.sec006_change_admin_role(integer, integer, boolean, text)
TO poliredi_admin_operator;

GRANT EXECUTE ON FUNCTION
    public.sec006_change_admin_access(integer, integer, boolean, text)
TO poliredi_admin_operator;

REVOKE INSERT
ON public.user_role_audit
FROM poliredi_app;

REVOKE INSERT
ON public.user_access_audit
FROM poliredi_app;

REVOKE USAGE, SELECT
ON SEQUENCE public.user_role_audit_id_seq
FROM poliredi_app;

REVOKE USAGE, SELECT
ON SEQUENCE public.user_access_audit_id_seq
FROM poliredi_app;

COMMIT;
