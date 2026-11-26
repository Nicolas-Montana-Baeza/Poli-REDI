-- SEC-006 S5D4B2E1
-- Validacion de permisos con PostgreSQL efimero.
BEGIN ISOLATION LEVEL SERIALIZABLE;

DO $verify$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_roles
        WHERE rolname = 'poliredi_admin_executor'
          AND (
              rolcanlogin OR rolsuper OR rolcreatedb
              OR rolcreaterole OR rolbypassrls
              OR rolinherit
          )
    ) THEN
        RAISE EXCEPTION
            'SEC006: rol ejecutor inseguro';
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM pg_auth_members m
        JOIN pg_roles parent
          ON parent.oid = m.roleid
        JOIN pg_roles member
          ON member.oid = m.member
        WHERE parent.rolname = 'poliredi_admin_operator'
          AND member.rolname = 'poliredi_admin_executor'
          AND m.set_option
          AND NOT m.inherit_option
          AND NOT m.admin_option
    ) THEN
        RAISE EXCEPTION
            'SEC006: pertenencia administrativa incorrecta';
    END IF;

    IF pg_has_role(
        'poliredi_app',
        'poliredi_admin_executor',
        'MEMBER'
    ) OR pg_has_role(
        'poliredi_app',
        'poliredi_admin_operator',
        'MEMBER'
    ) THEN
        RAISE EXCEPTION
            'SEC006: runtime pertenece a un rol privilegiado';
    END IF;

    IF pg_has_role(
        'poliredi_admin_executor',
        'poliredi_identity_operator',
        'MEMBER'
    ) THEN
        RAISE EXCEPTION
            'SEC006: ejecutor puede vincular identidades';
    END IF;

    IF has_column_privilege(
        'poliredi_admin_executor',
        'public.users',
        'is_admin',
        'UPDATE'
    ) OR has_column_privilege(
        'poliredi_admin_executor',
        'public.users',
        'is_blocked',
        'UPDATE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: ejecutor conserva UPDATE directo';
    END IF;

    IF has_column_privilege(
        'poliredi_admin_executor',
        'public.users',
        'email',
        'SELECT'
    ) THEN
        RAISE EXCEPTION
            'SEC006: ejecutor tiene lectura excesiva';
    END IF;

    IF has_function_privilege(
        'poliredi_admin_executor',
        'public.sec006_change_admin_role(integer,integer,boolean,text)',
        'EXECUTE'
    ) THEN
        RAISE EXCEPTION
            'SEC006: privilegios heredados automaticamente';
    END IF;
END
$verify$;

-- Obtener identificadores mientras el propietario tiene acceso.
SELECT
    (
        SELECT id FROM public.users
        WHERE email = 'sec006-s5c-actor@example.invalid'
    ) AS actor_id,
    (
        SELECT id FROM public.users
        WHERE email = 'sec006-s5c-unrelated@example.invalid'
    ) AS target_id
\gset sec006_

-- Simular una sesion autenticada como el rol ejecutor.
-- Solo se permite esta simulacion desde el superusuario
-- de la base efimera.
SET LOCAL SESSION AUTHORIZATION poliredi_admin_executor;

DO $identity$
BEGIN
    IF session_user <> 'poliredi_admin_executor'
       OR current_user <> 'poliredi_admin_executor'
    THEN
        RAISE EXCEPTION
            'SEC006: simulacion del principal incorrecta';
    END IF;
END
$identity$;

-- La consulta de identidad debe funcionar sin
-- otorgar lectura general sobre users.
SELECT id, tenant_id, entra_oid, is_admin, is_blocked
FROM public.users
WHERE id = :'sec006_actor_id'::integer;

-- Escrituras directas deben seguir prohibidas.
DO $deny$
BEGIN
    BEGIN
        UPDATE public.users
        SET is_admin = true
        WHERE id = 2147483647;

        RAISE EXCEPTION
            'SEC006: UPDATE directo aceptado';
    EXCEPTION
        WHEN insufficient_privilege THEN NULL;
    END;
END
$deny$;

-- Solo ahora se activa el operador.
SET LOCAL ROLE poliredi_admin_operator;

DO $role$
BEGIN
    IF session_user <> 'poliredi_admin_executor'
       OR current_user <> 'poliredi_admin_operator'
    THEN
        RAISE EXCEPTION
            'SEC006: activacion de rol incorrecta';
    END IF;
END
$role$;

-- Ejecucion administrativa transaccional.
SELECT public.sec006_change_admin_role(
    :'sec006_actor_id'::integer,
    :'sec006_target_id'::integer,
    true,
    'Prueba del principal administrativo'
);

RESET ROLE;

-- Los efectos de la prueba no se conservan.
ROLLBACK;
