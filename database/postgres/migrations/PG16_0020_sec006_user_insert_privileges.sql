-- SEC-006 S5D3
-- Restringir altas directas de cuentas privilegiadas.
-- No modificar las migraciones originales.

BEGIN;

REVOKE INSERT, DELETE
ON TABLE public.users
FROM poliredi_app;

-- El servidor puede crear identidades nuevas,
-- pero no asignar privilegios ni desbloquear
-- usuarios durante un INSERT.
GRANT INSERT (
    email,
    full_name,
    tenant_id,
    entra_oid
)
ON TABLE public.users
TO poliredi_app;

COMMIT;
