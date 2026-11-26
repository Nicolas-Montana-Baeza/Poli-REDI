-- SEC-006 E3B2B: exclusivamente para PostgreSQL efimero.

INSERT INTO public.users (
    email, full_name, is_admin, is_blocked,
    tenant_id, entra_oid
)
VALUES
(
    'sec006-errors-actor@example.invalid',
    'SEC006 Error Actor',
    true, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'f0000000-0000-4000-8000-0000000024a1'
),
(
    'sec006-errors-target@example.invalid',
    'SEC006 Error Target',
    false, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'f0000000-0000-4000-8000-0000000024b1'
),
(
    'sec006-errors-blocked@example.invalid',
    'SEC006 Error Blocked',
    false, true,
    'a0000000-0000-4000-8000-0000000024a1',
    'f0000000-0000-4000-8000-0000000024c1'
);
