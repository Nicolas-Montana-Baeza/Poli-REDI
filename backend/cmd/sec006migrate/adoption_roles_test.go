package main

import (
	"strings"
	"testing"
)

func emptySEC006RoleInventory() sec006RoleInventory {
	roles := make(map[string]sec006RoleAttributes)

	for _, expected := range sec006ExpectedRoles {
		roles[expected.Name] = sec006RoleAttributes{}
	}

	return sec006RoleInventory{
		Complete: true,
		Roles:    roles,
	}
}

func completeSEC006RoleInventory() sec006RoleInventory {
	inventory := emptySEC006RoleInventory()

	for name := range inventory.Roles {
		inventory.Roles[name] = sec006RoleAttributes{
			Exists: true,
		}
	}

	inventory.Memberships = []sec006RoleMembership{
		{
			Role:      "poliredi_admin_operator",
			Member:    "poliredi_admin_executor",
			SetOption: true,
		},
	}

	return inventory
}

func TestSEC006RoleContract(t *testing.T) {
	t.Run("roles_aun_no_creados", func(t *testing.T) {
		issues := reviewSEC006RoleContract(
			emptySEC006RoleInventory(),
		)

		if len(issues) != 0 {
			t.Fatalf("resultado: %v", issues)
		}
	})

	t.Run("roles_conformes", func(t *testing.T) {
		issues := reviewSEC006RoleContract(
			completeSEC006RoleInventory(),
		)

		if len(issues) != 0 {
			t.Fatalf("resultado: %v", issues)
		}
	})

	tests := []struct {
		name   string
		change func(*sec006RoleInventory)
	}{
		{
			name: "inventario_incompleto",
			change: func(i *sec006RoleInventory) {
				i.Complete = false
			},
		},
		{
			name: "atributos_desconocidos",
			change: func(i *sec006RoleInventory) {
				delete(
					i.Roles,
					"poliredi_sec006_identity_owner",
				)
			},
		},
		{
			name: "login_inesperado",
			change: func(i *sec006RoleInventory) {
				r := i.Roles["poliredi_admin_operator"]
				r.CanLogin = true
				i.Roles["poliredi_admin_operator"] = r
			},
		},
		{
			name: "superuser",
			change: func(i *sec006RoleInventory) {
				r := i.Roles["poliredi_admin_executor"]
				r.IsSuperuser = true
				i.Roles["poliredi_admin_executor"] = r
			},
		},
		{
			name: "createrole",
			change: func(i *sec006RoleInventory) {
				r := i.Roles["poliredi_identity_operator"]
				r.CanCreateRole = true
				i.Roles["poliredi_identity_operator"] = r
			},
		},
		{
			name: "bypassrls",
			change: func(i *sec006RoleInventory) {
				r := i.Roles["poliredi_sec006_admin_owner"]
				r.CanBypassRLS = true
				i.Roles["poliredi_sec006_admin_owner"] = r
			},
		},
		{
			name: "herencia_inesperada",
			change: func(i *sec006RoleInventory) {
				r := i.Roles["poliredi_admin_executor"]
				r.Inherits = true
				i.Roles["poliredi_admin_executor"] = r
			},
		},
		{
			name: "falta_membresia",
			change: func(i *sec006RoleInventory) {
				i.Memberships = nil
			},
		},
		{
			name: "admin_option",
			change: func(i *sec006RoleInventory) {
				i.Memberships[0].AdminOption = true
			},
		},
		{
			name: "inherit_option",
			change: func(i *sec006RoleInventory) {
				i.Memberships[0].InheritOption = true
			},
		},
		{
			name: "set_option_ausente",
			change: func(i *sec006RoleInventory) {
				i.Memberships[0].SetOption = false
			},
		},
		{
			name: "membresia_app_no_autorizada",
			change: func(i *sec006RoleInventory) {
				i.Memberships = append(
					i.Memberships,
					sec006RoleMembership{
						Role:      "poliredi_admin_operator",
						Member:    "poliredi_app",
						SetOption: true,
					},
				)
			},
		},
		{
			name: "rol_externo_otorgado",
			change: func(i *sec006RoleInventory) {
				i.Memberships = append(
					i.Memberships,
					sec006RoleMembership{
						Role:      "pg_read_all_data",
						Member:    "poliredi_admin_executor",
						SetOption: true,
					},
				)
			},
		},
		{
			name: "ejecutor_sin_operador",
			change: func(i *sec006RoleInventory) {
				r := i.Roles["poliredi_admin_operator"]
				r.Exists = false
				i.Roles["poliredi_admin_operator"] = r
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inventory := completeSEC006RoleInventory()
			tt.change(&inventory)

			issues := reviewSEC006RoleContract(inventory)

			if len(issues) == 0 {
				t.Fatal("estado inseguro aceptado")
			}

			t.Log(strings.Join(issues, "; "))
		})
	}
}

func TestSEC006RoleContractNeverAuthorizesApply(t *testing.T) {
	issues := reviewSEC006RoleContract(
		completeSEC006RoleInventory(),
	)

	if len(issues) != 0 {
		t.Fatalf("contrato esperado conforme: %v", issues)
	}

	if err := run([]string{"apply"}); err == nil {
		t.Fatal("apply fue habilitado")
	}
}
