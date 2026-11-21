-- Poli-REDI MVP4 / SEC-006 S5A
-- Auditoria de vinculaciones historicas supervisadas.
-- No crea ninguna vinculacion automaticamente.
-- Aplicar exclusivamente con el rol propietario.

BEGIN;

CREATE TABLE IF NOT EXISTS user_identity_link_audit (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    target_user_id integer NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,

    actor_user_id integer NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,

    approved_by_user_id integer NOT NULL
        REFERENCES users(id) ON DELETE RESTRICT,

    tenant_id uuid NOT NULL,
    entra_oid uuid NOT NULL,

    approval_reference varchar(120) NOT NULL,
    reason varchar(500) NOT NULL,

    linked_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT uq_identity_link_target
        UNIQUE (target_user_id),

    CONSTRAINT uq_identity_link_external
        UNIQUE (tenant_id, entra_oid),

    CONSTRAINT ck_identity_link_distinct_people CHECK (
        target_user_id <> actor_user_id
        AND target_user_id <> approved_by_user_id
        AND actor_user_id <> approved_by_user_id
    ),

    CONSTRAINT ck_identity_link_reference CHECK (
        char_length(btrim(approval_reference))
        BETWEEN 8 AND 120
    ),

    CONSTRAINT ck_identity_link_reason CHECK (
        char_length(btrim(reason)) BETWEEN 10 AND 500
    )
);

CREATE INDEX IF NOT EXISTS ix_identity_link_actor
    ON user_identity_link_audit (
        actor_user_id, linked_at DESC
    );

CREATE INDEX IF NOT EXISTS ix_identity_link_approver
    ON user_identity_link_audit (
        approved_by_user_id, linked_at DESC
    );

-- Los privilegios predeterminados del esquema pueden
-- incluir UPDATE y DELETE. Se revocan expresamente.

REVOKE ALL PRIVILEGES
    ON TABLE user_identity_link_audit
    FROM PUBLIC, poliredi_app;

GRANT SELECT, INSERT
    ON TABLE user_identity_link_audit
    TO poliredi_app;

REVOKE ALL PRIVILEGES
    ON SEQUENCE user_identity_link_audit_id_seq
    FROM PUBLIC, poliredi_app;

GRANT USAGE, SELECT
    ON SEQUENCE user_identity_link_audit_id_seq
    TO poliredi_app;

COMMIT;
