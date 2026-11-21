package main

import (
	"strings"
	"testing"
)

func cleanAdoptionFacts() adoptionFacts {
	roles := make(map[string]bool)
	attributes := make(map[string]sec006RoleAttributes)

	for _, role := range sec006ExpectedRoles {
		roles[role.Name] = false
		attributes[role.Name] = sec006RoleAttributes{}
	}

	return adoptionFacts{
		DatabaseName:      "sec006_real_migrations_probe",
		PostgresMajor:     16,
		SessionUser:       "poliredi_owner",
		CurrentUser:       "poliredi_owner",
		BaselineVerified:  true,
		HistoryTableFound: true,
		ClusterRoles:      roles,
		RoleInventory: sec006RoleInventory{
			Complete: true,
			Roles:    attributes,
		},
	}
}

func asAdoptionRecord(m migration) appliedRecord {
	return appliedRecord{
		Number:   m.Number,
		Filename: m.Filename,
		SHA256:   m.SHA256,
	}
}

func TestAdoptionPreflightRules(t *testing.T) {
	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	t.Run("base_limpia_solo_revision", func(t *testing.T) {
		facts := cleanAdoptionFacts()

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionReview ||
			len(report.Blockers) != 0 ||
			len(report.Pending) != 10 {
			t.Fatalf("resultado: %+v", report)
		}
	})

	t.Run("rol_global_sin_historial", func(t *testing.T) {
		facts := cleanAdoptionFacts()
		facts.ClusterRoles["poliredi_admin_executor"] = true
		facts.RoleInventory.Roles["poliredi_admin_executor"] = sec006RoleAttributes{
			Exists: true,
		}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatalf("rol previo aceptado: %+v", report)
		}
	})

	t.Run("baseline_sin_verificar", func(t *testing.T) {
		facts := cleanAdoptionFacts()
		facts.BaselineVerified = false

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("baseline sin verificar aceptada")
		}
	})

	t.Run("historial_ausente", func(t *testing.T) {
		facts := cleanAdoptionFacts()
		facts.HistoryTableFound = false

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("historial ausente aceptado")
		}
	})

	t.Run("historial_modificado", func(t *testing.T) {
		facts := cleanAdoptionFacts()

		record := asAdoptionRecord(plan[0])
		record.SHA256 = strings.Repeat("0", 64)

		facts.History = []appliedRecord{record}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("checksum alterado aceptado")
		}
	})

	t.Run("historial_parcial_consistente", func(t *testing.T) {
		facts := cleanAdoptionFacts()

		for _, item := range plan[:4] {
			facts.History = append(
				facts.History,
				asAdoptionRecord(item),
			)
		}

		facts.ClusterRoles["poliredi_identity_operator"] = true
		facts.RoleInventory.Roles["poliredi_identity_operator"] = sec006RoleAttributes{
			Exists: true,
		}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionReview ||
			len(report.Pending) != 6 {
			t.Fatalf("historial parcial: %+v", report)
		}
	})

	t.Run("rol_requerido_ausente", func(t *testing.T) {
		facts := cleanAdoptionFacts()

		for _, item := range plan[:4] {
			facts.History = append(
				facts.History,
				asAdoptionRecord(item),
			)
		}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("rol requerido ausente aceptado")
		}
	})

	t.Run("historial_completo", func(t *testing.T) {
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
				sec006RoleAttributes{Exists: true}
		}

		facts.RoleInventory.Memberships =
			[]sec006RoleMembership{
				{
					Role:      "poliredi_admin_operator",
					Member:    "poliredi_admin_executor",
					SetOption: true,
				},
			}

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionReview ||
			len(report.Pending) != 0 {
			t.Fatalf("historial completo: %+v", report)
		}
	})

	t.Run("rol_desconocido", func(t *testing.T) {
		facts := cleanAdoptionFacts()
		delete(
			facts.ClusterRoles,
			"poliredi_admin_operator",
		)

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("estado desconocido aceptado")
		}
	})

	t.Run("version_no_validada", func(t *testing.T) {
		facts := cleanAdoptionFacts()
		facts.PostgresMajor = 18

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("PostgreSQL 18 aceptado")
		}
	})

	t.Run("principal_incorrecto", func(t *testing.T) {
		facts := cleanAdoptionFacts()
		facts.SessionUser = "poliredi_app"
		facts.CurrentUser = "poliredi_app"

		report := reviewAdoptionFacts(plan, facts)

		if report.Verdict != adoptionBlocked {
			t.Fatal("principal de API aceptado")
		}
	})
}

func TestAdoptionNeverAuthorizesApply(t *testing.T) {
	plan, err := loadPlan(repositoryRoot())
	if err != nil {
		t.Fatal(err)
	}

	report := reviewAdoptionFacts(
		plan,
		cleanAdoptionFacts(),
	)

	if report.Verdict != adoptionReview {
		t.Fatalf("resultado inesperado: %s", report.Verdict)
	}

	if err := run([]string{"apply"}); err == nil {
		t.Fatal("apply publico fue habilitado")
	}
}
