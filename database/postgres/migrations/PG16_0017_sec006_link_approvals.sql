-- Poli-REDI MVP4 / SEC-006 S5B
-- Aprobaciones externas para vinculacion supervisada.
-- Esta migracion no vincula usuarios.

BEGIN;

CREATE TABLE IF NOT EXISTS user_identity_link_approvals (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    target_user_id integer NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,

    approved_by_user_id integer NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,

    tenant_id uuid NOT NULL,
    entra_oid uuid NOT NULL,

    approval_reference varchar(120) NOT NULL UNIQUE,
    verification_reference varchar(120) NOT NULL,
    reason varchar(500) NOT NULL,

    approved_at timestamptz NOT NULL
        DEFAULT CURRENT_TIMESTAMP,

    expires_at timestamptz NOT NULL,

    CONSTRAINT ck_identity_approval_distinct CHECK (
        target_user_id <> approved_by_user_id
    ),

    CONSTRAINT ck_identity_approval_reference CHECK (
        char_length(btrim(approval_reference))
        BETWEEN 8 AND 120
    ),

    CONSTRAINT ck_identity_verification_reference CHECK (
        char_length(btrim(verification_reference))
        BETWEEN 8 AND 120
    ),

    CONSTRAINT ck_identity_approval_reason CHECK (
        char_length(btrim(reason)) BETWEEN 10 AND 500
    ),

    CONSTRAINT ck_identity_approval_expiration CHECK (
        expires_at > approved_at
        AND expires_at <= approved_at + INTERVAL '30 days'
    )
);

CREATE INDEX IF NOT EXISTS ix_identity_approval_target
    ON user_identity_link_approvals (
        target_user_id, expires_at DESC
    );

CREATE INDEX IF NOT EXISTS ix_identity_approval_external
    ON user_identity_link_approvals (
        tenant_id, entra_oid
    );

-- Las aprobaciones se generan solo mediante
-- un procedimiento institucional privilegiado.
-- El backend no puede inventarlas ni modificarlas.

REVOKE ALL PRIVILEGES
    ON TABLE user_identity_link_approvals
    FROM PUBLIC, poliredi_app;

GRANT SELECT
    ON TABLE user_identity_link_approvals
    TO poliredi_app;

REVOKE ALL PRIVILEGES
    ON SEQUENCE user_identity_link_approvals_id_seq
    FROM PUBLIC, poliredi_app;

COMMIT;
