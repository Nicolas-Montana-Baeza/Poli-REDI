-- SEC-006 S5B: pruebas sobre PostgreSQL efimero.
-- Todos los registros de prueba son reversibles.

BEGIN;

DO $sec006$
BEGIN
    IF to_regclass(
        'public.user_identity_link_approvals'
    ) IS NULL THEN
        RAISE EXCEPTION 'SEC006: falta tabla de aprobaciones';
    END IF;

    IF NOT has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_approvals',
        'SELECT'
    ) THEN
        RAISE EXCEPTION 'SEC006: falta lectura de aprobaciones';
    END IF;

    IF has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_approvals',
        'INSERT'
    ) OR has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_approvals',
        'UPDATE'
    ) OR has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_approvals',
        'DELETE'
    ) OR has_table_privilege(
        'poliredi_app',
        'public.user_identity_link_approvals',
        'TRUNCATE'
    ) THEN
        RAISE EXCEPTION 'SEC006: runtime puede alterar aprobaciones';
    END IF;

    IF has_sequence_privilege(
        'poliredi_app',
        'public.user_identity_link_approvals_id_seq',
        'USAGE'
    ) THEN
        RAISE EXCEPTION 'SEC006: runtime puede usar secuencia';
    END IF;
END
$sec006$;

DO $sec006$
DECLARE
    target_id integer;
    approver_id integer;
    approval_count integer;
BEGIN
    INSERT INTO users (email, full_name)
    VALUES (
        'sec006-s5b-target@example.invalid',
        'Cuenta historica S5B'
    )
    RETURNING id INTO target_id;

    INSERT INTO users (
        email, full_name, is_admin
    )
    VALUES (
        'sec006-s5b-approver@example.invalid',
        'Aprobador S5B', true
    )
    RETURNING id INTO approver_id;

    -- Aprobacion de prueba emitida por el propietario
    -- exclusivamente dentro de la transaccion efimera.
    INSERT INTO user_identity_link_approvals (
        target_user_id,
        approved_by_user_id,
        tenant_id,
        entra_oid,
        approval_reference,
        verification_reference,
        reason,
        expires_at
    )
    VALUES (
        target_id,
        approver_id,
        'a1234567-1234-1234-1234-123456789abc',
        'b1234567-1234-1234-1234-123456789abc',
        'SEC006-S5B-001',
        'VERIF-SEC006-001',
        'Identidad comprobada en prueba efimera',
        CURRENT_TIMESTAMP + INTERVAL '7 days'
    );

    -- No se puede reutilizar la referencia.
    BEGIN
        INSERT INTO user_identity_link_approvals (
            target_user_id,
            approved_by_user_id,
            tenant_id,
            entra_oid,
            approval_reference,
            verification_reference,
            reason,
            expires_at
        )
        VALUES (
            target_id,
            approver_id,
            'a1234567-1234-1234-1234-123456789abc',
            'c1234567-1234-1234-1234-123456789abc',
            'SEC006-S5B-001',
            'VERIF-SEC006-002',
            'Referencia duplicada de prueba',
            CURRENT_TIMESTAMP + INTERVAL '7 days'
        );

        RAISE EXCEPTION 'SEC006: referencia duplicada aceptada';
    EXCEPTION
        WHEN unique_violation THEN NULL;
    END;

    -- No se admite una autoaprobacion del destino.
    BEGIN
        INSERT INTO user_identity_link_approvals (
            target_user_id,
            approved_by_user_id,
            tenant_id,
            entra_oid,
            approval_reference,
            verification_reference,
            reason,
            expires_at
        )
        VALUES (
            target_id,
            target_id,
            'a1234567-1234-1234-1234-123456789abc',
            'd1234567-1234-1234-1234-123456789abc',
            'SEC006-S5B-002',
            'VERIF-SEC006-003',
            'Autoaprobacion prohibida de prueba',
            CURRENT_TIMESTAMP + INTERVAL '7 days'
        );

        RAISE EXCEPTION 'SEC006: autoaprobacion aceptada';
    EXCEPTION
        WHEN check_violation THEN NULL;
    END;

    -- No se admite una aprobacion ya vencida.
    BEGIN
        INSERT INTO user_identity_link_approvals (
            target_user_id,
            approved_by_user_id,
            tenant_id,
            entra_oid,
            approval_reference,
            verification_reference,
            reason,
            expires_at
        )
        VALUES (
            target_id,
            approver_id,
            'a1234567-1234-1234-1234-123456789abc',
            'e1234567-1234-1234-1234-123456789abc',
            'SEC006-S5B-003',
            'VERIF-SEC006-004',
            'Aprobacion vencida de prueba',
            CURRENT_TIMESTAMP - INTERVAL '1 day'
        );

        RAISE EXCEPTION 'SEC006: aprobacion vencida aceptada';
    EXCEPTION
        WHEN check_violation THEN NULL;
    END;

    SELECT count(*)
    INTO approval_count
    FROM user_identity_link_approvals
    WHERE target_user_id = target_id;

    IF approval_count <> 1 THEN
        RAISE EXCEPTION 'SEC006: conteo incorrecto';
    END IF;

    -- Registrar una aprobacion no debe vincular al usuario.
    IF EXISTS (
        SELECT 1 FROM users
        WHERE id = target_id
          AND (
              tenant_id IS NOT NULL
              OR entra_oid IS NOT NULL
          )
    ) THEN
        RAISE EXCEPTION 'SEC006: vinculacion automatica';
    END IF;
END
$sec006$;

ROLLBACK;
