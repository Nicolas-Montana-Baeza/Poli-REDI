-- SEC-006 E3B3C7M
-- Evidencia estructural parcial de las migraciones 0001-0015.
-- No certifica por si sola el historial de migraciones.
-- No concede permisos ni modifica objetos o datos.

BEGIN TRANSACTION READ ONLY;

DO $baseline$
DECLARE
    object_name text;
BEGIN
    -- Tablas representativas de MVP1, MVP2 y MVP3.
    FOREACH object_name IN ARRAY ARRAY[
        'venues',
        'users',
        'resources',
        'activities',
        'reservation_policies',
        'reservation_policy_resources',
        'reservation_policy_durations',
        'reservations',
        'availability_blocks',
        'reservation_policy_group_resources',
        'participants',
        'institutional_units',
        'institutional_unit_memberships',
        'institutional_activities',
        'institutional_activity_schedules',
        'institutional_activity_schedule_exceptions',
        'notifications',
        'institutional_activity_schedule_exception_revisions',
        'user_access_audit',
        'user_role_audit'
    ]
    LOOP
        IF to_regclass(
            format('public.%I', object_name)
        ) IS NULL THEN
            RAISE EXCEPTION
                'SEC006 BASELINE: falta tabla %',
                object_name;
        END IF;
    END LOOP;

    -- Indices de auditoria y revisiones.
    FOREACH object_name IN ARRAY ARRAY[
        'idx_occurrence_revisions_exception',
        'idx_user_access_audit_target',
        'idx_user_role_audit_target',
        'ix_notifications_user_read_created'
    ]
    LOOP
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_class idx
            JOIN pg_catalog.pg_namespace ns
              ON ns.oid = idx.relnamespace
            JOIN pg_catalog.pg_index ind
              ON ind.indexrelid = idx.oid
            WHERE ns.nspname = 'public'
              AND idx.relname = object_name
              AND ind.indisvalid
              AND ind.indisready
        ) THEN
            RAISE EXCEPTION
                'SEC006 BASELINE: indice ausente o invalido %',
                object_name;
        END IF;
    END LOOP;

    -- Funciones relevantes de versiones anteriores.
    FOREACH object_name IN ARRAY ARRAY[
        'set_updated_at',
        'validate_mvp1_reservation',
        'validate_mvp1_availability_block',
        'validate_mvp3_reservation_venue',
        'prevent_schedule_exception_rewrite'
    ]
    LOOP
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_proc p
            JOIN pg_catalog.pg_namespace ns
              ON ns.oid = p.pronamespace
            WHERE ns.nspname = 'public'
              AND p.proname = object_name
              AND p.prokind = 'f'
        ) THEN
            RAISE EXCEPTION
                'SEC006 BASELINE: funcion ausente %',
                object_name;
        END IF;
    END LOOP;

    -- Triggers activos en las tablas correspondientes.
    IF NOT EXISTS (
        SELECT 1
        FROM pg_catalog.pg_trigger t
        WHERE t.tgrelid = 'public.users'::regclass
          AND t.tgname = 'trg_users_updated_at'
          AND t.tgenabled IN ('O', 'A')
    ) OR NOT EXISTS (
        SELECT 1
        FROM pg_catalog.pg_trigger t
        WHERE t.tgrelid = 'public.reservations'::regclass
          AND t.tgname = 'trg_validate_mvp1_reservation'
          AND t.tgenabled IN ('O', 'A')
    ) OR NOT EXISTS (
        SELECT 1
        FROM pg_catalog.pg_trigger t
        WHERE t.tgrelid = 'public.reservations'::regclass
          AND t.tgname = 'trg_check_mvp3_reservation_venue'
          AND t.tgenabled IN ('O', 'A')
    ) THEN
        RAISE EXCEPTION
            'SEC006 BASELINE: trigger necesario ausente o inactivo';
    END IF;

    -- Restricciones de las dos tablas de auditoria MVP3.
    FOREACH object_name IN ARRAY ARRAY[
        'ck_user_access_actual_change',
        'ck_user_access_no_self',
        'ck_user_access_reason',
        'ck_user_role_changed',
        'ck_user_role_no_self',
        'ck_user_role_reason'
    ]
    LOOP
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_constraint c
            WHERE c.conname = object_name
              AND c.conrelid IN (
                  'public.user_access_audit'::regclass,
                  'public.user_role_audit'::regclass
              )
              AND c.contype = 'c'
              AND c.convalidated
        ) THEN
            RAISE EXCEPTION
                'SEC006 BASELINE: restriccion ausente %',
                object_name;
        END IF;
    END LOOP;

    -- Columnas fundamentales de ambas auditorias.
    FOREACH object_name IN ARRAY ARRAY[
        'user_access_audit',
        'user_role_audit'
    ]
    LOOP
        IF (
            SELECT count(DISTINCT a.attname)
            FROM pg_catalog.pg_attribute a
            WHERE a.attrelid =
                format('public.%I', object_name)::regclass
              AND a.attnum > 0
              AND NOT a.attisdropped
              AND a.attname = ANY(ARRAY[
                  'id',
                  'target_user_id',
                  'actor_user_id',
                  'reason',
                  'changed_at'
              ])
        ) <> 5 THEN
            RAISE EXCEPTION
                'SEC006 BASELINE: columnas de auditoria incompletas %',
                object_name;
        END IF;
    END LOOP;
END
$baseline$;

ROLLBACK;
