-- Poli-REDI REP-002
-- Funciones SQL de acceso controlado.
-- Requiere migraciones anteriores y roles SEC-006.
-- No ejecutar sobre PostgreSQL persistente sin autorizacion.

BEGIN;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_admin_operator'
    ) OR NOT EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_admin_executor'
    ) THEN
        RAISE EXCEPTION
            'REP002: faltan roles SEC-006';
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_rep002_definer'
    ) THEN
        CREATE ROLE poliredi_rep002_definer
            NOLOGIN NOINHERIT;
    END IF;

    IF EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_rep002_definer'
          AND (
              rolcanlogin OR rolsuper OR
              rolcreaterole OR rolcreatedb OR
              rolreplication OR rolbypassrls
          )
    ) THEN
        RAISE EXCEPTION
            'REP002: rol propietario inseguro';
    END IF;
END;
$$;

GRANT USAGE ON SCHEMA public
    TO poliredi_rep002_definer;

GRANT SELECT (id, is_admin, is_blocked)
    ON public.users TO poliredi_rep002_definer;

GRANT SELECT (id, user_id)
    ON public.reservations TO poliredi_rep002_definer;

GRANT SELECT, INSERT
    ON public.user_infractions
    TO poliredi_rep002_definer;

GRANT INSERT
    ON public.user_infraction_audit,
       public.notifications
    TO poliredi_rep002_definer;

GRANT USAGE
    ON SEQUENCE public.user_infractions_id_seq,
                public.user_infraction_audit_id_seq,
                public.notifications_id_seq
    TO poliredi_rep002_definer;

CREATE FUNCTION public.rep002_create_infraction_snapshot(
    p_actor integer,
    p_target integer,
    p_reservation integer,
    p_reason text
)
RETURNS jsonb
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $function$
DECLARE
    saved public.user_infractions%ROWTYPE;
BEGIN
    IF p_actor IS NULL OR p_target IS NULL
       OR p_actor <= 0 OR p_target <= 0
       OR p_actor = p_target
       OR p_reason IS NULL
       OR p_reason <> btrim(p_reason)
       OR char_length(p_reason) NOT BETWEEN 10 AND 2000
       OR (p_reservation IS NOT NULL AND p_reservation <= 0)
    THEN
        RAISE EXCEPTION 'REP002: solicitud invalida'
            USING ERRCODE = '22023';
    END IF;

    PERFORM 1
    FROM public.users
    WHERE id = p_actor
      AND is_admin = true
      AND is_blocked = false
    ;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'REP002: actor no autorizado'
            USING ERRCODE = '42501';
    END IF;

    PERFORM 1
    FROM public.users
    WHERE id = p_target
    ;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'REP002: usuario inexistente'
            USING ERRCODE = '23503';
    END IF;

    IF p_reservation IS NOT NULL THEN
        PERFORM 1
        FROM public.reservations
        WHERE id = p_reservation
          AND user_id = p_target
        ;

        IF NOT FOUND THEN
            RAISE EXCEPTION 'REP002: reserva incompatible'
                USING ERRCODE = '23503';
        END IF;
    END IF;

    INSERT INTO public.user_infractions (
        target_user_id,
        actor_user_id,
        reservation_id,
        reason
    )
    VALUES (
        p_target,
        p_actor,
        p_reservation,
        p_reason
    )
    RETURNING * INTO saved;

    -- El trigger de PG16_0026 registra auditoria
    -- y notificacion en esta misma transaccion.

    RETURN jsonb_build_object(
        'id', saved.id,
        'target_user_id', saved.target_user_id,
        'actor_user_id', saved.actor_user_id,
        'reservation_id', saved.reservation_id,
        'reason', saved.reason,
        'created_at', saved.created_at
    );
END;
$function$;

CREATE FUNCTION public.rep002_list_infractions_snapshot(
    p_actor integer,
    p_target integer
)
RETURNS jsonb
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $function$
DECLARE
    result jsonb;
BEGIN
    IF p_actor IS NULL OR p_target IS NULL
       OR p_actor <= 0 OR p_target <= 0
       OR p_actor = p_target
    THEN
        RAISE EXCEPTION 'REP002: solicitud invalida'
            USING ERRCODE = '22023';
    END IF;

    PERFORM 1
    FROM public.users
    WHERE id = p_actor
      AND is_admin = true
      AND is_blocked = false
    ;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'REP002: actor no autorizado'
            USING ERRCODE = '42501';
    END IF;

    PERFORM 1
    FROM public.users
    WHERE id = p_target
    ;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'REP002: usuario inexistente'
            USING ERRCODE = '23503';
    END IF;

    SELECT COALESCE(
        jsonb_agg(to_jsonb(i) ORDER BY i.created_at DESC, i.id DESC),
        '[]'::jsonb
    )
    INTO result
    FROM (
        SELECT id, target_user_id, actor_user_id,
               reservation_id, reason, created_at
        FROM public.user_infractions
        WHERE target_user_id = p_target
        ORDER BY created_at DESC, id DESC
        LIMIT 20
    ) AS i;

    RETURN result;
END;
$function$;

-- Propietario de privilegios mínimos.
-- CREATE temporal solo para permitir ALTER OWNER.
-- Ambas operaciones se realizan en una transaccion.
GRANT CREATE ON SCHEMA public
    TO poliredi_rep002_definer;

ALTER FUNCTION public.rep002_create_infraction_snapshot(
    integer, integer, integer, text
) OWNER TO poliredi_rep002_definer;

ALTER FUNCTION public.rep002_list_infractions_snapshot(
    integer, integer
) OWNER TO poliredi_rep002_definer;

REVOKE CREATE ON SCHEMA public
    FROM poliredi_rep002_definer;

-- PostgreSQL concede EXECUTE a PUBLIC por defecto.
-- Se revoca explícitamente.
REVOKE ALL ON FUNCTION
    public.rep002_create_infraction_snapshot(
        integer, integer, integer, text
    ) FROM PUBLIC;

REVOKE ALL ON FUNCTION
    public.rep002_list_infractions_snapshot(
        integer, integer
    ) FROM PUBLIC;

GRANT USAGE ON SCHEMA public
    TO poliredi_admin_operator,
       poliredi_admin_executor;

GRANT EXECUTE ON FUNCTION
    public.rep002_create_infraction_snapshot(
        integer, integer, integer, text
    ) TO poliredi_admin_operator;

GRANT EXECUTE ON FUNCTION
    public.rep002_list_infractions_snapshot(
        integer, integer
    ) TO poliredi_admin_executor;

COMMIT;
