-- Poli-REDI SEC-006 S5D1
-- Migracion para PostgreSQL 16 efimero.
-- Proteger actualizaciones de identidad y auditoria.

BEGIN;

CREATE OR REPLACE FUNCTION public.sec006_guard_identity_update()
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
    ) AND CURRENT_USER <> table_owner THEN
        RAISE EXCEPTION USING
            ERRCODE = '42501',
            MESSAGE = 'SEC006: escritura de identidad no autorizada';
    END IF;

    RETURN NEW;
END
$guard$;

DROP TRIGGER IF EXISTS trg_sec006_guard_identity ON public.users;

CREATE TRIGGER trg_sec006_guard_identity
BEFORE UPDATE OF tenant_id, entra_oid
ON public.users
FOR EACH ROW
EXECUTE FUNCTION public.sec006_guard_identity_update();

REVOKE ALL ON FUNCTION
    public.sec006_guard_identity_update()
FROM PUBLIC;

CREATE OR REPLACE FUNCTION
public.sec006_apply_historical_identity_link(
    p_actor integer,
    p_target integer,
    p_reference text
)
RETURNS bigint
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $link$
DECLARE
    approval record;
    subject record;
    checked_count integer := 0;
    updated_count integer;
    audit_id bigint;
BEGIN
    IF p_actor IS NULL OR p_actor <= 0
        OR p_target IS NULL OR p_target <= 0
        OR p_actor = p_target
        OR p_reference IS NULL
        OR p_reference !~ '^[A-Za-z0-9_.-]{8,120}$'
    THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0601',
            MESSAGE = 'SEC006: solicitud no autorizada';
    END IF;

    SELECT
        target_user_id,
        approved_by_user_id,
        tenant_id,
        entra_oid,
        reason
    INTO approval
    FROM public.user_identity_link_approvals
    WHERE approval_reference = p_reference
      AND approved_at <= clock_timestamp()
      AND expires_at > clock_timestamp();

    IF NOT FOUND THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0601',
            MESSAGE = 'SEC006: aprobacion invalida';
    END IF;

    IF approval.target_user_id <> p_target
        OR approval.approved_by_user_id = p_actor
        OR approval.approved_by_user_id = p_target
    THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0601',
            MESSAGE = 'SEC006: aprobacion incompatible';
    END IF;

    -- Mismo orden de bloqueo utilizado por el repositorio Go.
    FOR subject IN
        SELECT id, is_admin, is_blocked, tenant_id, entra_oid
        FROM public.users
        WHERE id IN (
            p_actor,
            p_target,
            approval.approved_by_user_id
        )
        ORDER BY id
        FOR UPDATE
    LOOP
        checked_count := checked_count + 1;

        IF subject.id = p_target THEN
            IF subject.tenant_id IS NOT NULL
                OR subject.entra_oid IS NOT NULL
            THEN
                RAISE EXCEPTION USING
                    ERRCODE = 'P0604',
                    MESSAGE = 'SEC006: identidad vinculada';
            END IF;
        ELSIF NOT subject.is_admin OR subject.is_blocked THEN
            RAISE EXCEPTION USING
                ERRCODE = 'P0602',
                MESSAGE = 'SEC006: administrador no autorizado';
        END IF;
    END LOOP;

    IF checked_count <> 3 THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0603',
            MESSAGE = 'SEC006: participantes inexistentes';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM public.users
        WHERE tenant_id = approval.tenant_id::text
          AND entra_oid = approval.entra_oid::text
    ) THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0604',
            MESSAGE = 'SEC006: identidad ocupada';
    END IF;

    UPDATE public.users
    SET tenant_id = approval.tenant_id::text,
        entra_oid = approval.entra_oid::text
    WHERE id = p_target
      AND tenant_id IS NULL
      AND entra_oid IS NULL;

    GET DIAGNOSTICS updated_count = ROW_COUNT;

    IF updated_count <> 1 THEN
        RAISE EXCEPTION USING
            ERRCODE = 'P0604',
            MESSAGE = 'SEC006: vinculacion concurrente';
    END IF;

    INSERT INTO public.user_identity_link_audit (
        target_user_id,
        actor_user_id,
        approved_by_user_id,
        tenant_id,
        entra_oid,
        approval_reference,
        reason
    )
    VALUES (
        p_target,
        p_actor,
        approval.approved_by_user_id,
        approval.tenant_id,
        approval.entra_oid,
        p_reference,
        approval.reason
    )
    RETURNING id INTO audit_id;

    RETURN audit_id;
END
$link$;

-- Las funciones nuevas obtienen EXECUTE para PUBLIC
-- por defecto. Restringirlo en la misma transaccion.
REVOKE ALL ON FUNCTION
    public.sec006_apply_historical_identity_link(
        integer, integer, text
    )
FROM PUBLIC;

GRANT EXECUTE ON FUNCTION
    public.sec006_apply_historical_identity_link(
        integer, integer, text
    )
TO poliredi_app;

-- La aplicación ya no inserta auditorías directamente.
REVOKE INSERT
ON public.user_identity_link_audit
FROM poliredi_app;

REVOKE USAGE, SELECT
ON SEQUENCE public.user_identity_link_audit_id_seq
FROM poliredi_app;

COMMIT;
