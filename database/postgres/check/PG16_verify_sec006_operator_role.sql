-- SEC-006 S5D2: verificar separación de privilegios.
-- Requiere fixtures S5C en PostgreSQL efímero.

BEGIN;

DO $check$
BEGIN
    IF has_function_privilege(
        'poliredi_app',
        'public.sec006_apply_historical_identity_link(integer,integer,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION 'SEC006: runtime aun puede vincular';
    END IF;

    IF NOT has_function_privilege(
        'poliredi_identity_operator',
        'public.sec006_apply_historical_identity_link(integer,integer,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION 'SEC006: operador no puede vincular';
    END IF;

    IF pg_has_role(
        'poliredi_app',
        'poliredi_identity_operator',
        'MEMBER'
    ) THEN
        RAISE EXCEPTION 'SEC006: runtime pertenece al rol operador';
    END IF;

    IF EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_identity_operator'
          AND (
              rolcanlogin OR rolsuper
              OR rolcreatedb OR rolcreaterole
          )
    ) THEN
        RAISE EXCEPTION 'SEC006: privilegios excesivos';
    END IF;
END
$check$;

SET LOCAL ROLE poliredi_app;

DO $negative$
BEGIN
    BEGIN
        PERFORM public.sec006_apply_historical_identity_link(
            0, 0, 'SEC006-NO-PERMITIDO'
        );
        RAISE EXCEPTION
            'SEC006: runtime ejecuto funcion protegida';
    EXCEPTION
        WHEN insufficient_privilege THEN NULL;
    END;
END
$negative$;

RESET ROLE;

-- Identificadores de prueba preparados por el propietario.
SELECT
    (
        SELECT id FROM public.users
        WHERE email = 'sec006-s5c-actor@example.invalid'
    ) AS actor_id,
    (
        SELECT id FROM public.users
        WHERE email = 'sec006-s5c-mismatch@example.invalid'
    ) AS target_id
\gset sec006_

SET LOCAL ROLE poliredi_identity_operator;

-- El operador puede usar la aprobación válida existente.
SELECT public.sec006_apply_historical_identity_link(
    :'sec006_actor_id'::integer,
    :'sec006_target_id'::integer,
    'SEC006-S5C-mismatch'
);

RESET ROLE;

DO $positive$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM public.users u
        JOIN public.user_identity_link_audit a
          ON a.target_user_id = u.id
        WHERE u.email =
            'sec006-s5c-mismatch@example.invalid'
          AND u.entra_oid =
            'f0000000-0000-4000-8000-000000000005'
          AND a.approval_reference =
            'SEC006-S5C-mismatch'
    ) THEN
        RAISE EXCEPTION
            'SEC006: operador no completo vinculacion auditada';
    END IF;
END
$positive$;

-- Revertir el ejercicio, incluidos identidad y auditoría.
ROLLBACK;
