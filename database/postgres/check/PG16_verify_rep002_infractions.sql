-- REP-002: verificador estructural.
-- Ejecutar SOLO contra una base efimera con PG16_0026 aplicada.
-- No modifica datos.

DO $rep002_verify$
BEGIN
    IF to_regclass('public.user_infractions') IS NULL THEN
        RAISE EXCEPTION 'REP002: falta user_infractions';
    END IF;

    IF to_regclass('public.user_infraction_audit') IS NULL THEN
        RAISE EXCEPTION 'REP002: falta user_infraction_audit';
    END IF;

    IF to_regprocedure(
        'public.rep002_after_infraction_insert()'
    ) IS NULL THEN
        RAISE EXCEPTION 'REP002: falta funcion trigger';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_trigger
        WHERE tgrelid = 'public.user_infractions'::regclass
          AND tgname = 'trg_rep002_infraction_created'
          AND NOT tgisinternal
          AND tgenabled = 'O'
    ) THEN
        RAISE EXCEPTION 'REP002: trigger ausente o deshabilitado';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'public.user_infractions'::regclass
          AND conname = 'ck_rep002_reason'
    ) THEN
        RAISE EXCEPTION 'REP002: falta validacion de motivo';
    END IF;

    RAISE NOTICE 'REP002: VERIFICACION ESTRUCTURAL PASS';
END;
$rep002_verify$;
