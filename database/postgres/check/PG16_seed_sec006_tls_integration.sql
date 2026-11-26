-- SEC-006 S5D4B2F2E2A
-- Exclusivamente PostgreSQL efimero, ejecutado como propietario.

INSERT INTO public.users (
    email, full_name, is_admin, is_blocked,
    tenant_id, entra_oid
)
VALUES
(
    'sec006-tls-actor@example.invalid',
    'SEC006 TLS Actor',
    true, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'c0000000-0000-4000-8000-0000000024d1'
),
(
    'sec006-tls-target@example.invalid',
    'SEC006 TLS Target',
    false, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'c0000000-0000-4000-8000-0000000024e1'
);
