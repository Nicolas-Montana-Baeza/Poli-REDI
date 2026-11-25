-- INFRA-007 / MVP3
-- Revocar UPDATE y DELETE sin alterar SELECT ni INSERT.
-- Compatible con MVP3 y el modelo restringido SEC-006.
-- Ejecutar con el propietario de los objetos PostgreSQL.

BEGIN;

REVOKE UPDATE, DELETE
ON TABLE
    public.user_access_audit,
    public.user_role_audit
FROM poliredi_app;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM (
            VALUES
                ('public.user_access_audit'::regclass),
                ('public.user_role_audit'::regclass)
        ) AS audit_table(rel)
        WHERE
            has_table_privilege(
                'poliredi_app', rel, 'UPDATE'
            )
            OR has_table_privilege(
                'poliredi_app', rel, 'DELETE'
            )
    ) THEN
        RAISE EXCEPTION
            'INFRA-007: permisos de auditoria inseguros';
    END IF;
END;
$$;

COMMIT;
