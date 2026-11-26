-- SEC-006 S5C: datos EXCLUSIVAMENTE para PostgreSQL efimero.
-- Ejecutar como propietario; nunca contra datos habituales.

BEGIN;

INSERT INTO users (
    email, full_name, is_admin, is_blocked
)
SELECT
    'sec006-s5c-' || slug || '@example.invalid',
    'Usuario de prueba ' || slug,
    admin,
    blocked
FROM (
    VALUES
        ('actor', true, false),
        ('approver', true, false),
        ('blocked-approver', true, true),
        ('outsider', false, false),
        ('ok', false, true),
        ('admin-target', true, false),
        ('unauthorized', false, false),
        ('blocked-approver-target', false, false),
        ('nonadmin-approver-target', false, false),
        ('expired', false, false),
        ('mismatch', false, false),
        ('unrelated', false, false),
        ('linked', false, false),
        ('occupied', false, false),
        ('occupant', false, false),
        ('rollback', false, false),
        ('race', false, false),
        ('self-approval', false, false)
) AS fixture(slug, admin, blocked);

UPDATE users
SET rut = '76543210-K'
WHERE email = 'sec006-s5c-ok@example.invalid';

UPDATE users
SET tenant_id = 'a1234567-1234-1234-1234-123456789abc',
    entra_oid = 'f0000000-0000-4000-8000-00000000000c'
WHERE email = 'sec006-s5c-linked@example.invalid';

UPDATE users
SET tenant_id = 'a1234567-1234-1234-1234-123456789abc',
    entra_oid = 'f0000000-0000-4000-8000-000000000007'
WHERE email = 'sec006-s5c-occupant@example.invalid';

WITH fixtures (
    slug, approver_slug, oid_suffix
) AS (
    VALUES
        ('ok', 'approver', '0001'),
        ('admin-target', 'approver', '000a'),
        ('unauthorized', 'approver', '0002'),
        ('blocked-approver-target', 'blocked-approver', '0003'),
        ('nonadmin-approver-target', 'outsider', '000b'),
        ('expired', 'approver', '0004'),
        ('mismatch', 'approver', '0005'),
        ('linked', 'approver', '0006'),
        ('occupied', 'approver', '0007'),
        ('rollback', 'approver', '0008'),
        ('race', 'approver', '0009'),
        ('self-approval', 'approver', '000d')
)
INSERT INTO user_identity_link_approvals (
    target_user_id,
    approved_by_user_id,
    tenant_id,
    entra_oid,
    approval_reference,
    verification_reference,
    reason,
    approved_at,
    expires_at
)
SELECT
    target.id,
    approver.id,
    'a1234567-1234-1234-1234-123456789abc'::uuid,
    (
        'f0000000-0000-4000-8000-00000000' ||
        fixture.oid_suffix
    )::uuid,
    'SEC006-S5C-' || fixture.slug,
    'VERIFY-S5C-' || fixture.slug,
    'Aprobacion ficticia para prueba de integracion',
    CASE
        WHEN fixture.slug = 'expired'
        THEN CURRENT_TIMESTAMP - INTERVAL '10 days'
        ELSE CURRENT_TIMESTAMP
    END,
    CASE
        WHEN fixture.slug = 'expired'
        THEN CURRENT_TIMESTAMP - INTERVAL '1 day'
        ELSE CURRENT_TIMESTAMP + INTERVAL '7 days'
    END
FROM fixtures AS fixture
JOIN users AS target
    ON target.email =
       'sec006-s5c-' || fixture.slug || '@example.invalid'
JOIN users AS approver
    ON approver.email =
       'sec006-s5c-' || fixture.approver_slug || '@example.invalid';

-- Auditoria preexistente que provocara fallo al insertar
-- una segunda auditoria para el mismo usuario. La
-- transaccion Go debera deshacer entonces el UPDATE users.
INSERT INTO user_identity_link_audit (
    target_user_id,
    actor_user_id,
    approved_by_user_id,
    tenant_id,
    entra_oid,
    approval_reference,
    reason
)
SELECT
    target.id,
    actor.id,
    approver.id,
    'a1234567-1234-1234-1234-123456789abc'::uuid,
    'f0000000-0000-4000-8000-00000000dead'::uuid,
    'SEC006-S5C-PREAUDIT',
    'Registro previo ficticio para probar rollback'
FROM users AS target
CROSS JOIN users AS actor
CROSS JOIN users AS approver
WHERE target.email = 'sec006-s5c-rollback@example.invalid'
  AND actor.email = 'sec006-s5c-actor@example.invalid'
  AND approver.email = 'sec006-s5c-approver@example.invalid';

COMMIT;
