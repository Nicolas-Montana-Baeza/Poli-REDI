-- SEC-006 E3B3C6S
-- BORRADOR: solo para PostgreSQL efimero.
-- No aplicar a bases persistentes sin validacion completa.

BEGIN;

-- Roles exclusivamente propietarios de funciones.
CREATE ROLE poliredi_sec006_identity_owner
    NOLOGIN NOINHERIT NOSUPERUSER
    NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;

CREATE ROLE poliredi_sec006_admin_owner
    NOLOGIN NOINHERIT NOSUPERUSER
    NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;

GRANT USAGE ON SCHEMA public
TO poliredi_sec006_identity_owner,
   poliredi_sec006_admin_owner;

-- Vinculacion de identidad: lectura y actualizacion limitada.
GRANT SELECT (
    id, is_admin, is_blocked, tenant_id, entra_oid
)
ON public.users
TO poliredi_sec006_identity_owner;

GRANT UPDATE (tenant_id, entra_oid)
ON public.users
TO poliredi_sec006_identity_owner;

GRANT SELECT (
    target_user_id, approved_by_user_id,
    tenant_id, entra_oid, reason,
    approval_reference, approved_at, expires_at
)
ON public.user_identity_link_approvals
TO poliredi_sec006_identity_owner;

GRANT INSERT (
    target_user_id, actor_user_id,
    approved_by_user_id, tenant_id, entra_oid,
    approval_reference, reason
)
ON public.user_identity_link_audit
TO poliredi_sec006_identity_owner;

GRANT SELECT (id)
ON public.user_identity_link_audit
TO poliredi_sec006_identity_owner;

GRANT USAGE
ON SEQUENCE public.user_identity_link_audit_id_seq
TO poliredi_sec006_identity_owner;

-- Administracion: lectura requerida por cambios y snapshots.
GRANT SELECT (
    id, email, full_name, rut,
    is_admin, is_blocked, tenant_id, entra_oid
)
ON public.users
TO poliredi_sec006_admin_owner;

GRANT UPDATE (is_admin, is_blocked)
ON public.users
TO poliredi_sec006_admin_owner;

GRANT INSERT (
    target_user_id, actor_user_id,
    previous_is_admin, new_is_admin, reason
)
ON public.user_role_audit
TO poliredi_sec006_admin_owner;

GRANT SELECT (
    id, target_user_id, actor_user_id,
    previous_is_admin, new_is_admin, reason, changed_at
)
ON public.user_role_audit
TO poliredi_sec006_admin_owner;

GRANT USAGE
ON SEQUENCE public.user_role_audit_id_seq
TO poliredi_sec006_admin_owner;

GRANT INSERT (
    target_user_id, actor_user_id,
    previous_is_blocked, new_is_blocked, reason
)
ON public.user_access_audit
TO poliredi_sec006_admin_owner;

GRANT SELECT (
    id, target_user_id, actor_user_id,
    previous_is_blocked, new_is_blocked, reason, changed_at
)
ON public.user_access_audit
TO poliredi_sec006_admin_owner;

GRANT USAGE
ON SEQUENCE public.user_access_audit_id_seq
TO poliredi_sec006_admin_owner;

-- El trigger permanece SECURITY INVOKER.
-- Autoriza al propietario original y al propietario controlado.
CREATE OR REPLACE FUNCTION
public.sec006_guard_identity_update()
RETURNS trigger
LANGUAGE plpgsql
AS $guard$
DECLARE
    table_owner text;
BEGIN
    SELECT pg_catalog.pg_get_userbyid(c.relowner)
    INTO table_owner
    FROM pg_catalog.pg_class c
    WHERE c.oid = TG_RELID;

    IF (
        OLD.tenant_id IS DISTINCT FROM NEW.tenant_id
        OR OLD.entra_oid IS DISTINCT FROM NEW.entra_oid
    )
    AND CURRENT_USER <> table_owner
    AND CURRENT_USER <> 'poliredi_sec006_identity_owner'
    THEN
        RAISE EXCEPTION USING
            ERRCODE = '42501',
            MESSAGE = 'SEC006: escritura de identidad no autorizada';
    END IF;

    RETURN NEW;
END
$guard$;

REVOKE ALL ON FUNCTION
public.sec006_guard_identity_update()
FROM PUBLIC;

-- Reasignacion explicita de las cinco funciones privilegiadas.
ALTER FUNCTION
public.sec006_apply_historical_identity_link(
    integer, integer, text
)
OWNER TO poliredi_sec006_identity_owner;

ALTER FUNCTION
public.sec006_change_admin_role(
    integer, integer, boolean, text
)
OWNER TO poliredi_sec006_admin_owner;

ALTER FUNCTION
public.sec006_change_admin_access(
    integer, integer, boolean, text
)
OWNER TO poliredi_sec006_admin_owner;

ALTER FUNCTION
public.sec006_change_admin_role_snapshot(
    integer, integer, boolean, text
)
OWNER TO poliredi_sec006_admin_owner;

ALTER FUNCTION
public.sec006_change_admin_access_snapshot(
    integer, integer, boolean, text
)
OWNER TO poliredi_sec006_admin_owner;

-- Verificaciones estructurales.
DO $verify$
DECLARE
    role_name text;
    function_count integer;
BEGIN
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
              AND NOT rolcreaterole
              AND NOT rolbypassrls
        ) THEN
            RAISE EXCEPTION
                'SEC006: propietario inseguro: %', role_name;
        END IF;

        IF EXISTS (
            SELECT 1
            FROM pg_catalog.pg_auth_members m
            JOIN pg_catalog.pg_roles r
              ON r.oid = m.roleid
            JOIN pg_catalog.pg_roles u
              ON u.oid = m.member
            WHERE r.rolname = role_name
               OR u.rolname = role_name
        ) THEN
            RAISE EXCEPTION
                'SEC006: membresia inesperada: %', role_name;
        END IF;
    END LOOP;

    SELECT count(*)
    INTO function_count
    FROM pg_catalog.pg_proc p
    JOIN pg_catalog.pg_namespace n
      ON n.oid = p.pronamespace
    JOIN pg_catalog.pg_roles r
      ON r.oid = p.proowner
    WHERE n.nspname = 'public'
      AND p.prosecdef
      AND (
          (
              p.proname = 'sec006_apply_historical_identity_link'
              AND r.rolname = 'poliredi_sec006_identity_owner'
          )
          OR
          (
              p.proname IN (
                  'sec006_change_admin_role',
                  'sec006_change_admin_access',
                  'sec006_change_admin_role_snapshot',
                  'sec006_change_admin_access_snapshot'
              )
              AND r.rolname = 'poliredi_sec006_admin_owner'
          )
      );

    IF function_count <> 5 THEN
        RAISE EXCEPTION
            'SEC006: propietarios incorrectos: %/5',
            function_count;
    END IF;

    IF has_column_privilege(
        'poliredi_app', 'public.users',
        'is_admin', 'UPDATE'
    ) OR has_column_privilege(
        'poliredi_app', 'public.users',
        'is_blocked', 'UPDATE'
    ) OR has_column_privilege(
        'poliredi_app', 'public.users',
        'tenant_id', 'UPDATE'
    ) OR has_column_privilege(
        'poliredi_app', 'public.users',
        'entra_oid', 'UPDATE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: API conserva UPDATE privilegiado';
    END IF;
END
$verify$;

COMMIT;
