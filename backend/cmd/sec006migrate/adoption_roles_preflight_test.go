package main

import (
	"strings"
	"testing"
)

func completeAdoptionRoleFacts(
	t *testing.T,
) ([]migration, adoptionFacts) {
	t.Helper()

	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	facts := cleanAdoptionFacts()

	for _, item := range plan {
		facts.History = append(
			facts.History,
			asAdoptionRecord(item),
		)
	}

	for _, role := range sec006ExpectedRoles {
		facts.ClusterRoles[role.Name] = true
		facts.RoleInventory.Roles[role.Name] =
			sec006RoleAttributes{
				Exists: true,
			}
	}

	facts.RoleInventory.Memberships =
		[]sec006RoleMembership{
			{
				Role:      "poliredi_admin_operator",
				Member:    "poliredi_admin_executor",
				SetOption: true,
			},
		}

	return plan, facts
}

func TestSEC006AdoptionRoleInventoryIntegration(
	t *testing.T,
) {
	plan, facts := completeAdoptionRoleFacts(t)

	t.Run("inventario_conforme_solo_revision", func(t *testing.T) {
		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionReview {
			t.Fatalf("resultado: %+v", report)
		}
	})

	t.Run("inventario_incompleto", func(t *testing.T) {
		unsafe := facts
		unsafe.RoleInventory.Complete = false

		report := reviewAdoptionFacts(plan, unsafe)

		if report.Verdict != adoptionBlocked {
			t.Fatal("inventario incompleto aceptado")
		}
	})

	t.Run("login_indebido", func(t *testing.T) {
		unsafe := facts

		inventory := facts.RoleInventory
		inventory.Roles = make(
			map[string]sec006RoleAttributes,
		)

		for name, attributes := range facts.RoleInventory.Roles {
			inventory.Roles[name] = attributes
		}

		attributes := inventory.Roles["poliredi_admin_executor"]
		attributes.CanLogin = true
		inventory.Roles["poliredi_admin_executor"] = attributes

		unsafe.RoleInventory = inventory

		report := reviewAdoptionFacts(plan, unsafe)

		if report.Verdict != adoptionBlocked {
			t.Fatal("LOGIN indebido aceptado")
		}

		if !strings.Contains(
			strings.Join(report.Blockers, "; "),
			"LOGIN inesperado",
		) {
			t.Fatalf("motivo incorrecto: %+v", report)
		}
	})

	t.Run("membresia_externa", func(t *testing.T) {
		unsafe := facts

		inventory := facts.RoleInventory
		inventory.Memberships = append(
			append(
				[]sec006RoleMembership(nil),
				inventory.Memberships...,
			),
			sec006RoleMembership{
				Role:      "pg_read_all_data",
				Member:    "poliredi_admin_executor",
				SetOption: true,
			},
		)

		unsafe.RoleInventory = inventory

		report := reviewAdoptionFacts(plan, unsafe)

		if report.Verdict != adoptionBlocked {
			t.Fatal("membresia externa aceptada")
		}
	})

	t.Run("inventarios_contradictorios", func(t *testing.T) {
		unsafe := facts

		unsafe.ClusterRoles = make(map[string]bool)

		for name, exists := range facts.ClusterRoles {
			unsafe.ClusterRoles[name] = exists
		}

		unsafe.ClusterRoles["poliredi_admin_executor"] = false

		report := reviewAdoptionFacts(plan, unsafe)

		if report.Verdict != adoptionBlocked {
			t.Fatal("inventarios inconsistentes aceptados")
		}

		if !strings.Contains(
			strings.Join(report.Blockers, "; "),
			"inventario de roles inconsistente",
		) {
			t.Fatalf("motivo incorrecto: %+v", report)
		}
	})
}
