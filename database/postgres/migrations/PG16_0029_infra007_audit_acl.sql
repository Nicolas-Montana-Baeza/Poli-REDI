-- INFRA-007 / MVP3
-- Restringir auditorias de acceso y roles a lectura e insercion.
-- Migracion aditiva, independiente de PG16_0016 a PG16_0028.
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
            NOT has_table_privilege(
                'poliredi_app', rel, 'SELECT'
            )
            OR NOT has_table_privilege(
                'poliredi_app', rel, 'INSERT'
            )
            OR has_table_privilege(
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
