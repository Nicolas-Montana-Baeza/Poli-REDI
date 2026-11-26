-- SEC-006 S5A
-- Verifica esquema, privilegios y restricciones.
-- Todas las filas de prueba se revierten.

BEGIN;

DO $sec006$
BEGIN
    IF to_regclass(
        'public.user_identity_link_audit'
    ) IS NULL THEN
        RAISE EXCEPTION 'SEC006: falta tabla de auditoria';
    END IF;

    IF NOT has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_audit',
        'SELECT'
    ) THEN
        RAISE EXCEPTION 'SEC006: falta permiso SELECT';
    END IF;

    IF has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_audit',
        'INSERT'
    ) THEN
        RAISE EXCEPTION 'SEC006: INSERT directo permitido';
    END IF;

    IF has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_audit',
        'UPDATE'
    ) OR has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_audit',
        'DELETE'
    ) OR has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_audit',
        'TRUNCATE'
    ) THEN
        RAISE EXCEPTION 'SEC006: auditoria modificable por runtime';
    END IF;

    IF has_sequence_privilege(
        'poliredi_app',
        'public.user_identity_link_audit_id_seq',
        'USAGE'
    ) OR has_sequence_privilege(
        'poliredi_app',
        'public.user_identity_link_audit_id_seq',
        'SELECT'
    ) THEN
        RAISE EXCEPTION
            'SEC006: runtime conserva acceso directo a secuencia';
    END IF;
END
$sec006$;

DO $sec006$
DECLARE
    target_id integer;
    actor_id integer;
    approver_id integer;
    other_target_id integer;
    audit_count integer;
BEGIN
    INSERT INTO users (
        email, full_name, is_admin, is_blocked
    )
    VALUES (
        'sec006-s5a-target@example.invalid',
        'Cuenta historica',
        false,
        false
    )
    RETURNING id INTO target_id;

    INSERT INTO users (
        email, full_name, is_admin, is_blocked
    )
    VALUES (
        'sec006-s5a-actor@example.invalid',
        'Administrador ejecutor',
        true,
        false
    )
    RETURNING id INTO actor_id;

    INSERT INTO users (
        email, full_name, is_admin, is_blocked
    )
    VALUES (
        'sec006-s5a-approver@example.invalid',
        'Administrador aprobador',
        true,
        false
    )
    RETURNING id INTO approver_id;

    INSERT INTO users (
        email, full_name, is_admin, is_blocked
    )
    VALUES (
        'sec006-s5a-other@example.invalid',
        'Otra cuenta historica',
        false,
        false
    )
    RETURNING id INTO other_target_id;

    INSERT INTO user_identity_link_audit (
        target_user_id,
        actor_user_id,
        approved_by_user_id,
        tenant_id,
        entra_oid,
        approval_reference,
        reason
    )
    VALUES (
        target_id,
        actor_id,
        approver_id,
        'a1234567-1234-1234-1234-123456789abc',
        'b1234567-1234-1234-1234-123456789abc',
        'SEC006-TEST-001',
        'Vinculacion verificada de prueba'
    );

    -- La tabla registra evidencia pero NO vincula usuarios.
    IF EXISTS (
        SELECT 1 FROM users
        WHERE id = target_id
          AND (
              tenant_id IS NOT NULL
              OR entra_oid IS NOT NULL
          )
    ) THEN
        RAISE EXCEPTION 'SEC006: vinculacion automatica inesperada';
    END IF;

    -- No se admite segunda vinculacion del mismo usuario.
    BEGIN
        INSERT INTO user_identity_link_audit (
            target_user_id,
            actor_user_id,
            approved_by_user_id,
            tenant_id,
            entra_oid,
            approval_reference,
            reason
        )
        VALUES (
            target_id,
            actor_id,
            approver_id,
            'a1234567-1234-1234-1234-123456789abc',
            'c1234567-1234-1234-1234-123456789abc',
            'SEC006-TEST-002',
            'Intento de vinculacion duplicada'
        );

        RAISE EXCEPTION 'SEC006: acepto usuario duplicado';
    EXCEPTION
        WHEN unique_violation THEN NULL;
    END;

    -- No se admite reutilizar la identidad externa.
    BEGIN
        INSERT INTO user_identity_link_audit (
            target_user_id,
            actor_user_id,
            approved_by_user_id,
            tenant_id,
            entra_oid,
            approval_reference,
            reason
        )
        VALUES (
            other_target_id,
            actor_id,
            approver_id,
            'a1234567-1234-1234-1234-123456789abc',
            'b1234567-1234-1234-1234-123456789abc',
            'SEC006-TEST-003',
            'Intento de identidad externa duplicada'
        );

        RAISE EXCEPTION 'SEC006: acepto identidad duplicada';
    EXCEPTION
        WHEN unique_violation THEN NULL;
    END;

    -- Ejecutor y aprobador deben ser distintos.
    BEGIN
        INSERT INTO user_identity_link_audit (
            target_user_id,
            actor_user_id,
            approved_by_user_id,
            tenant_id,
            entra_oid,
            approval_reference,
            reason
        )
        VALUES (
            other_target_id,
            actor_id,
            actor_id,
            'a1234567-1234-1234-1234-123456789abc',
            'd1234567-1234-1234-1234-123456789abc',
            'SEC006-TEST-004',
            'Intento sin aprobador independiente'
        );

        RAISE EXCEPTION 'SEC006: acepto autoaprobacion';
    EXCEPTION
        WHEN check_violation THEN NULL;
    END;

    SELECT count(*)
    INTO audit_count
    FROM user_identity_link_audit
    WHERE target_user_id IN (
        target_id, other_target_id
    );

    IF audit_count <> 1 THEN
        RAISE EXCEPTION 'SEC006: conteo de auditoria incorrecto';
    END IF;
END
$sec006$;

ROLLBACK;
