-- SEC-006 S5D4B2F2D2C3C
-- Exclusivo para PostgreSQL 16 efimero. Ejecutar como propietario.

INSERT INTO public.users (
    email, full_name, is_admin, is_blocked,
    tenant_id, entra_oid
)
VALUES
(
    'sec006-private-http-actor@example.invalid',
    'SEC006 Private HTTP Actor',
    true, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'c0000000-0000-4000-8000-0000000024a1'
),
(
    'sec006-private-http-target@example.invalid',
    'SEC006 Private HTTP Target',
    false, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'c0000000-0000-4000-8000-0000000024b1'
),
(
    'sec006-private-http-blocked@example.invalid',
    'SEC006 Private HTTP Blocked',
    true, true,
    'a0000000-0000-4000-8000-0000000024a1',
    'c0000000-0000-4000-8000-0000000024c1'
);
