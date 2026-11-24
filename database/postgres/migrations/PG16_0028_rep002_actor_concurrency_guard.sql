-- REP-002: impedir escrituras usando permisos revocados
-- después del snapshot de una transacción SERIALIZABLE.
BEGIN;

DO $check$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_rep002_actor_lock'
    ) THEN
        RAISE EXCEPTION 'REP002: rol de bloqueo ya existe';
    END IF;

    IF to_regclass('public.user_infractions') IS NULL
       OR NOT EXISTS (
           SELECT 1 FROM pg_roles
           WHERE rolname = 'poliredi_rep002_definer'
             AND rolcanlogin = false
       )
    THEN
        RAISE EXCEPTION 'REP002: falta migracion 0026/0027';
    END IF;
END
$check$;

-- Rol exclusivo de bloqueo. Nunca es un login ni
-- se concede como miembro a otro principal.
CREATE ROLE poliredi_rep002_actor_lock
    NOLOGIN NOINHERIT
    NOSUPERUSER NOCREATEDB NOCREATEROLE
    NOREPLICATION NOBYPASSRLS;

GRANT USAGE ON SCHEMA public
    TO poliredi_rep002_actor_lock;

-- FOR SHARE requiere UPDATE en alguna columna.
-- No se conceden permisos para modificar privilegios
-- administrativos, identidades ni claves.
GRANT SELECT (id, is_admin, is_blocked),
      UPDATE (updated_at)
ON public.users
TO poliredi_rep002_actor_lock;

CREATE FUNCTION public.rep002_lock_actor_before_insert()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public, pg_temp
AS $function$
BEGIN
    -- Este bloqueo debe mantenerse hasta el final
    -- de la transaccion que registra la infraccion.
    --
    -- Si el actor fue modificado después del snapshot
    -- SERIALIZABLE, PostgreSQL abortará con 40001.
    PERFORM 1
    FROM public.users
    WHERE id = NEW.actor_user_id
      AND is_admin = true
      AND is_blocked = false
    FOR SHARE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'REP002: actor no autorizado'
            USING ERRCODE = '42501';
    END IF;

    RETURN NEW;
END;
$function$;

-- La funcion conserva privilegios del rol aislado;
-- nunca se ejecuta con privilegios de postgres.
GRANT CREATE ON SCHEMA public
TO poliredi_rep002_actor_lock;

ALTER FUNCTION public.rep002_lock_actor_before_insert()
OWNER TO poliredi_rep002_actor_lock;

REVOKE CREATE ON SCHEMA public
FROM poliredi_rep002_actor_lock;

REVOKE ALL ON FUNCTION
public.rep002_lock_actor_before_insert()
FROM PUBLIC;

GRANT EXECUTE ON FUNCTION
public.rep002_lock_actor_before_insert()
TO poliredi_rep002_definer;

-- Se ejecuta para toda insercion, antes del trigger
-- de auditoria y notificaciones existente.
CREATE TRIGGER trg_rep002_lock_actor_before_insert
BEFORE INSERT ON public.user_infractions
FOR EACH ROW
EXECUTE FUNCTION public.rep002_lock_actor_before_insert();

COMMIT;
