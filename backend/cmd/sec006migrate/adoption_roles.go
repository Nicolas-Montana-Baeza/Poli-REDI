package main

import "fmt"

// sec006RoleAttributes representa los atributos
// observados de un rol administrado por SEC-006.
type sec006RoleAttributes struct {
	Exists        bool
	CanLogin      bool
	Inherits      bool
	IsSuperuser   bool
	CanCreateDB   bool
	CanCreateRole bool
	CanReplicate  bool
	CanBypassRLS  bool
}

// sec006RoleMembership representa una membresia
// del catalogo global de PostgreSQL.
//
// Role es el rol otorgado; Member, quien lo recibe.
type sec006RoleMembership struct {
	Role          string
	Member        string
	AdminOption   bool
	InheritOption bool
	SetOption     bool
}

// sec006RoleInventory es un inventario observado.
//
// Complete solo puede ser true si la futura consulta
// de pg_catalog ha inspeccionado todos los roles
// esperados y todas las membresias donde participan.
type sec006RoleInventory struct {
	Complete    bool
	Roles       map[string]sec006RoleAttributes
	Memberships []sec006RoleMembership
}

// reviewSEC006RoleContract es una politica offline.
// No autoriza operaciones de escritura.
//
// Una ausencia conocida de roles es valida en una
// instalacion anterior a SEC-006. Corresponde al
// historial determinar si debieran existir.
func reviewSEC006RoleContract(
	inventory sec006RoleInventory,
) []string {
	var blockers []string

	block := func(reason string) {
		blockers = append(blockers, reason)
	}

	if !inventory.Complete {
		block("inventario de roles incompleto")
	}

	for _, expected := range sec006ExpectedRoles {
		role, known := inventory.Roles[expected.Name]

		if !known {
			block("estado desconocido: " + expected.Name)
			continue
		}

		if !role.Exists {
			continue
		}

		if role.CanLogin {
			block(expected.Name + ": LOGIN inesperado")
		}
		if role.Inherits {
			block(expected.Name + ": INHERIT inesperado")
		}
		if role.IsSuperuser {
			block(expected.Name + ": SUPERUSER inesperado")
		}
		if role.CanCreateDB {
			block(expected.Name + ": CREATEDB inesperado")
		}
		if role.CanCreateRole {
			block(expected.Name + ": CREATEROLE inesperado")
		}
		if role.CanReplicate {
			block(expected.Name + ": REPLICATION inesperado")
		}
		if role.CanBypassRLS {
			block(expected.Name + ": BYPASSRLS inesperado")
		}
	}

	operator := inventory.Roles["poliredi_admin_operator"]
	executor := inventory.Roles["poliredi_admin_executor"]

	if executor.Exists && !operator.Exists {
		block("ejecutor existe sin operador administrativo")
	}

	expectedMembershipCount := 0

	for _, membership := range inventory.Memberships {
		// Por contrato, el inventario debe contener
		// solo aristas que involucren al menos un
		// rol SEC-006 administrado.
		involvesSEC006 := false

		for _, role := range sec006ExpectedRoles {
			if membership.Role == role.Name ||
				membership.Member == role.Name {
				involvesSEC006 = true
				break
			}
		}

		if !involvesSEC006 {
			block(fmt.Sprintf(
				"membresia fuera del inventario: %s -> %s",
				membership.Role,
				membership.Member,
			))
			continue
		}

		allowed := membership.Role ==
			"poliredi_admin_operator" &&
			membership.Member ==
				"poliredi_admin_executor"

		if !allowed {
			block(fmt.Sprintf(
				"membresia no autorizada: %s -> %s",
				membership.Role,
				membership.Member,
			))
			continue
		}

		expectedMembershipCount++

		if !operator.Exists || !executor.Exists {
			block("membresia sin ambos roles existentes")
		}

		if membership.AdminOption {
			block("ejecutor posee ADMIN OPTION")
		}

		if membership.InheritOption {
			block("ejecutor hereda permisos administrativos")
		}

		if !membership.SetOption {
			block("ejecutor no puede asumir rol operador")
		}
	}

	if expectedMembershipCount > 1 {
		block("membresia operador-ejecutor duplicada")
	}

	if operator.Exists && executor.Exists &&
		expectedMembershipCount == 0 {
		block("falta membresia operador-ejecutor")
	}

	return blockers
}
