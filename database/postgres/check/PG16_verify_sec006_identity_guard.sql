-- SEC-006 S5D1: pruebas de permisos.
-- Ejecutar solamente en PostgreSQL efimero.

BEGIN;

DO $check$
BEGIN
    IF has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_audit',
        'INSERT'
    ) THEN
        RAISE EXCEPTION 'SEC006: auditoria directamente escribible';
    END IF;

    IF NOT has_function_privilege(
        'poliredi_app',
        'public.sec006_apply_historical_identity_link(integer,integer,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION 'SEC006: falta funcion controlada';
    END IF;
END
$check$;

SET LOCAL ROLE poliredi_app;

DO $test$
BEGIN
    -- La cuenta admin del seed existe en el entorno efimero.
    BEGIN
        UPDATE public.users
        SET
            tenant_id = 'a1234567-1234-1234-1234-123456789abc',
            entra_oid = 'b1234567-1234-1234-1234-123456789abc'
        WHERE email = 'admin@poliredi.local';

        RAISE EXCEPTION
            'SEC006: UPDATE directo de identidad permitido';
    EXCEPTION
        WHEN insufficient_privilege THEN NULL;
    END;

    BEGIN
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
            1, 2, 3,
            'a1234567-1234-1234-1234-123456789abc',
            'b1234567-1234-1234-1234-123456789abc',
            'SEC006-DIRECT-WRITE',
            'Insercion directa no autorizada de prueba'
        );

        RAISE EXCEPTION
            'SEC006: INSERT directo de auditoria permitido';
    EXCEPTION
        WHEN insufficient_privilege THEN NULL;
    END;
END
$test$;

RESET ROLE;

ROLLBACK;
