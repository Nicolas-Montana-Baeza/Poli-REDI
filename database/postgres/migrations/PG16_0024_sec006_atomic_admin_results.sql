-- SEC-006 S5D4B2F2D2A
-- Ejecutar exclusivamente como propietario PostgreSQL.
-- Esta migración no modifica los permisos de poliredi_app.
BEGIN;

CREATE OR REPLACE FUNCTION public.sec006_change_admin_role_snapshot(
    p_actor_id integer,
    p_target_id integer,
    p_state boolean,
    p_reason text
)
RETURNS jsonb
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
    v_audit_id bigint;
    v_result jsonb;
BEGIN
    -- La función existente aplica las reglas administrativas
    -- y registra la auditoría dentro de esta misma transacción.
    v_audit_id := public.sec006_change_admin_role(
        p_actor_id,
        p_target_id,
        p_state,
        p_reason
    );

    -- Obtener el estado y la auditoría antes del COMMIT.
    SELECT pg_catalog.jsonb_build_object(
        'user', pg_catalog.jsonb_build_object(
            'id', u.id,
            'email', u.email,
            'fullName', u.full_name,
            'rut', COALESCE(u.rut, ''),
            'isAdmin', u.is_admin,
            'isBlocked', u.is_blocked,
            'oid', COALESCE(u.entra_oid, ''),
            'tenantId', COALESCE(u.tenant_id, '')
        ),
        'audit', pg_catalog.jsonb_build_object(
            'id', a.id,
            'targetUserId', a.target_user_id,
            'actorUserId', a.actor_user_id,
            'actorName', actor.full_name,
            'previousIsAdmin', a.previous_is_admin,
            'newIsAdmin', a.new_is_admin,
            'reason', a.reason,
            'changedAt', a.changed_at
        )
    )
    INTO STRICT v_result
    FROM public.user_role_audit AS a
    JOIN public.users AS u
      ON u.id = a.target_user_id
    JOIN public.users AS actor
      ON actor.id = a.actor_user_id
    WHERE a.id = v_audit_id
      AND a.target_user_id = p_target_id
      AND a.actor_user_id = p_actor_id
      AND a.new_is_admin = p_state
      AND u.is_admin = p_state
      AND a.reason = pg_catalog.btrim(p_reason);

    RETURN v_result;
END;
$function$;

REVOKE ALL ON FUNCTION
    public.sec006_change_admin_role_snapshot(
        integer, integer, boolean, text
    )
FROM PUBLIC;

REVOKE ALL ON FUNCTION
    public.sec006_change_admin_role_snapshot(
        integer, integer, boolean, text
    )
FROM poliredi_app, poliredi_admin_executor;

GRANT EXECUTE ON FUNCTION
    public.sec006_change_admin_role_snapshot(
        integer, integer, boolean, text
    )
TO poliredi_admin_operator;

CREATE OR REPLACE FUNCTION public.sec006_change_admin_access_snapshot(
    p_actor_id integer,
    p_target_id integer,
    p_state boolean,
    p_reason text
)
RETURNS jsonb
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
    v_audit_id bigint;
    v_result jsonb;
BEGIN
    -- La función existente aplica las reglas administrativas
    -- y registra la auditoría dentro de esta misma transacción.
    v_audit_id := public.sec006_change_admin_access(
        p_actor_id,
        p_target_id,
        p_state,
        p_reason
    );

    -- Obtener el estado y la auditoría antes del COMMIT.
    SELECT pg_catalog.jsonb_build_object(
        'user', pg_catalog.jsonb_build_object(
            'id', u.id,
            'email', u.email,
            'fullName', u.full_name,
            'rut', COALESCE(u.rut, ''),
            'isAdmin', u.is_admin,
            'isBlocked', u.is_blocked,
            'oid', COALESCE(u.entra_oid, ''),
            'tenantId', COALESCE(u.tenant_id, '')
        ),
        'audit', pg_catalog.jsonb_build_object(
            'id', a.id,
            'targetUserId', a.target_user_id,
            'actorUserId', a.actor_user_id,
            'actorName', actor.full_name,
            'previousIsBlocked', a.previous_is_blocked,
            'newIsBlocked', a.new_is_blocked,
            'reason', a.reason,
            'changedAt', a.changed_at
        )
    )
    INTO STRICT v_result
    FROM public.user_access_audit AS a
    JOIN public.users AS u
      ON u.id = a.target_user_id
    JOIN public.users AS actor
      ON actor.id = a.actor_user_id
    WHERE a.id = v_audit_id
      AND a.target_user_id = p_target_id
      AND a.actor_user_id = p_actor_id
      AND a.new_is_blocked = p_state
      AND u.is_blocked = p_state
      AND a.reason = pg_catalog.btrim(p_reason);

    RETURN v_result;
END;
$function$;

REVOKE ALL ON FUNCTION
    public.sec006_change_admin_access_snapshot(
        integer, integer, boolean, text
    )
FROM PUBLIC;

REVOKE ALL ON FUNCTION
    public.sec006_change_admin_access_snapshot(
        integer, integer, boolean, text
    )
FROM poliredi_app, poliredi_admin_executor;

GRANT EXECUTE ON FUNCTION
    public.sec006_change_admin_access_snapshot(
        integer, integer, boolean, text
    )
TO poliredi_admin_operator;

COMMIT;
