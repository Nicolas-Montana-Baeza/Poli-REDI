package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// observeSEC006RoleInventoryTx consulta atributos
// y membresias globales usando una transaccion
// proporcionada por el llamador.
//
// No inicia transacciones, no ejecuta DDL y no
// autoriza aplicaciones de migraciones.
//
// Complete solo se establece tras leer exitosamente
// ambos conjuntos de resultados.
func observeSEC006RoleInventoryTx(
	ctx context.Context,
	tx pgx.Tx,
) (sec006RoleInventory, error) {
	inventory := sec006RoleInventory{
		Roles: make(map[string]sec006RoleAttributes),
	}

	if ctx == nil || tx == nil {
		return inventory, errors.New(
			"SEC006: inventario sin contexto o transaccion",
		)
	}

	names := make([]string, 0, len(sec006ExpectedRoles))

	for _, expected := range sec006ExpectedRoles {
		names = append(names, expected.Name)

		// El valor inicial indica ausencia observada.
		// No se considera inventario completo hasta
		// terminar todas las consultas.
		inventory.Roles[expected.Name] =
			sec006RoleAttributes{}
	}

	// Solo se consultan atributos publicos del rol;
	// nunca se solicitan contrasenas de pg_authid.
	rows, err := tx.Query(ctx, `
		SELECT
			rolname::text,
			rolcanlogin,
			rolinherit,
			rolsuper,
			rolcreatedb,
			rolcreaterole,
			rolreplication,
			rolbypassrls
		FROM pg_catalog.pg_roles
		WHERE rolname = ANY($1::text[])
	`, names)

	if err != nil {
		return inventory, fmt.Errorf(
			"SEC006: consultar atributos de roles: %w",
			err,
		)
	}

	for rows.Next() {
		var name string
		var role sec006RoleAttributes

		err = rows.Scan(
			&name,
			&role.CanLogin,
			&role.Inherits,
			&role.IsSuperuser,
			&role.CanCreateDB,
			&role.CanCreateRole,
			&role.CanReplicate,
			&role.CanBypassRLS,
		)
		if err != nil {
			rows.Close()
			return inventory, err
		}

		role.Exists = true
		inventory.Roles[name] = role
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return inventory, fmt.Errorf(
			"SEC006: lectura de atributos incompleta: %w",
			err,
		)
	}

	// Examinar ambas direcciones:
	// - roles SEC006 otorgados a otros principales
	// - roles externos otorgados a principales SEC006
	//
	// El catalogo incluye opciones de membresia
	// compatibles con PostgreSQL 16 y 17.
	rows, err = tx.Query(ctx, `
		SELECT
			granted.rolname::text,
			member.rolname::text,
			m.admin_option,
			m.inherit_option,
			m.set_option
		FROM pg_catalog.pg_auth_members AS m
		JOIN pg_catalog.pg_roles AS granted
		  ON granted.oid = m.roleid
		JOIN pg_catalog.pg_roles AS member
		  ON member.oid = m.member
		WHERE granted.rolname = ANY($1::text[])
		   OR member.rolname = ANY($1::text[])
		ORDER BY
			granted.rolname,
			member.rolname
	`, names)

	if err != nil {
		return inventory, fmt.Errorf(
			"SEC006: consultar membresias: %w",
			err,
		)
	}

	for rows.Next() {
		var membership sec006RoleMembership

		err = rows.Scan(
			&membership.Role,
			&membership.Member,
			&membership.AdminOption,
			&membership.InheritOption,
			&membership.SetOption,
		)
		if err != nil {
			rows.Close()
			return inventory, err
		}

		inventory.Memberships = append(
			inventory.Memberships,
			membership,
		)
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return inventory, fmt.Errorf(
			"SEC006: lectura de membresias incompleta: %w",
			err,
		)
	}

	inventory.Complete = true

	return inventory, nil
}
