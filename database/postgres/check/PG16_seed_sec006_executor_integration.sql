-- SEC-006 S5D4B2E2B: fixtures exclusivos de PostgreSQL efimero.
BEGIN;

INSERT INTO public.users (
    email, full_name, tenant_id, entra_oid,
    is_admin, is_blocked
)
VALUES (
    'sec006-e2b-actor@example.invalid',
    'SEC006 Ejecutor Actor',
    '11111111-1111-4111-8111-111111111111',
    '22222222-2222-4222-8222-222222222222',
    true, false
);

INSERT INTO public.users (
    email, full_name, is_admin, is_blocked
)
VALUES (
    'sec006-e2b-target@example.invalid',
    'SEC006 Ejecutor Target',
    false, false
);

COMMIT;
