-- SEC-006 S5D4B2F2D2C2
-- Solo para PostgreSQL efimero.
-- Ejecutar como propietario.

INSERT INTO public.users (
    email, full_name, is_admin, is_blocked,
    tenant_id, entra_oid
)
VALUES
(
    'sec006-atomic-go-actor@example.invalid',
    'SEC006 Atomic Go Actor',
    true, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'b0000000-0000-4000-8000-0000000024a1'
),
(
    'sec006-atomic-go-target@example.invalid',
    'SEC006 Atomic Go Target',
    false, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'b0000000-0000-4000-8000-0000000024b1'
),
(
    'sec006-atomic-go-rollback@example.invalid',
    'SEC006 Atomic Go Rollback',
    false, false,
    'a0000000-0000-4000-8000-0000000024a1',
    'b0000000-0000-4000-8000-0000000024c1'
);
