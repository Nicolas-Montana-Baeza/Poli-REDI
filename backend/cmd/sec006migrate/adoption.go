package main

import (
	"fmt"
	"strings"
)

// adoptionFacts representa observaciones que, en una
// etapa posterior, deberan obtenerse del servidor real.
//
// NO constituye una autorizacion para ejecutar SQL.
type adoptionFacts struct {
	DatabaseName      string
	PostgresMajor     int
	SessionUser       string
	CurrentUser       string
	BaselineVerified  bool
	HistoryTableFound bool
	History           []appliedRecord

	// La presencia de cada rol debe conocerse.
	// Una clave ausente no equivale a rol inexistente.
	ClusterRoles  map[string]bool
	RoleInventory sec006RoleInventory
}

type adoptionReport struct {
	Verdict  string
	Blockers []string
	Pending  []migration
}

const (
	adoptionBlocked = "BLOQUEADO"
	adoptionReview  = "REVISION_MANUAL_REQUERIDA"
)

type expectedRole struct {
	Name         string
	CreatedSince int
}

var sec006ExpectedRoles = []expectedRole{
	{"poliredi_identity_operator", 19},
	{"poliredi_admin_operator", 22},
	{"poliredi_admin_executor", 23},
	{"poliredi_sec006_identity_owner", 25},
	{"poliredi_sec006_admin_owner", 25},
}

// reviewAdoptionFacts evalua inconsistencias conocidas.
//
// El mejor resultado posible es REVISION_MANUAL_REQUERIDA.
// Nunca devuelve autorizacion de despliegue.
//
// BaselineVerified solo podra considerarse fiable
// cuando exista una comprobacion real y documentada.
func reviewAdoptionFacts(
	plan []migration,
	facts adoptionFacts,
) adoptionReport {
	report := adoptionReport{
		Verdict: adoptionBlocked,
	}

	addBlocker := func(reason string) {
		report.Blockers = append(
			report.Blockers, reason,
		)
	}

	if facts.PostgresMajor != 16 &&
		facts.PostgresMajor != 17 {
		addBlocker(fmt.Sprintf(
			"version PostgreSQL no validada: %d",
			facts.PostgresMajor,
		))
	}

	if strings.TrimSpace(facts.DatabaseName) == "" {
		addBlocker("base de datos no identificada")
	}

	if facts.SessionUser != "poliredi_owner" ||
		facts.CurrentUser != facts.SessionUser {
		addBlocker(
			"principal distinto del propietario ensayado",
		)
	}

	if !facts.BaselineVerified {
		addBlocker(
			"linea base 0001-0015 no verificada",
		)
	}

	if !facts.HistoryTableFound {
		addBlocker(
			"historial SEC-006 ausente",
		)
	}

	historyValid := false
	lastApplied := 15

	if facts.HistoryTableFound {
		pending, err := pendingMigrations(
			plan,
			facts.History,
		)

		if err != nil {
			addBlocker(
				"historial inconsistente: " + err.Error(),
			)
		} else {
			historyValid = true
			report.Pending = pending

			if len(facts.History) > 0 {
				lastApplied = facts.History[len(facts.History)-1].Number
			}
		}
	}

	for _, role := range sec006ExpectedRoles {
		exists, known := facts.ClusterRoles[role.Name]

		if !known {
			addBlocker(
				"estado de rol desconocido: " + role.Name,
			)
			continue
		}

		// Si el historial es invalido, tampoco
		// podemos inferir el estado esperado.
		if !historyValid {
			continue
		}

		expected := lastApplied >= role.CreatedSince

		if exists && !expected {
			addBlocker(fmt.Sprintf(
				"rol %s existe antes de migracion %04d",
				role.Name,
				role.CreatedSince,
			))
		}

		if !exists && expected {
			addBlocker(fmt.Sprintf(
				"rol %s falta pese a migracion %04d",
				role.Name,
				role.CreatedSince,
			))
		}
	}

	if !facts.RoleInventory.Complete {
		addBlocker("inventario detallado de roles incompleto")
	} else {
		for _, issue := range reviewSEC006RoleContract(
			facts.RoleInventory,
		) {
			addBlocker("contrato de roles: " + issue)
		}

		// Comprobar consistencia con el mapa anterior.
		for _, expected := range sec006ExpectedRoles {
			attributes, known := facts.RoleInventory.Roles[expected.Name]
			exists, existsKnown := facts.ClusterRoles[expected.Name]

			if !known || !existsKnown {
				addBlocker(
					"estado de rol incompleto: " +
						expected.Name,
				)
				continue
			}

			if attributes.Exists != exists {
				addBlocker(
					"inventario de roles inconsistente: " +
						expected.Name,
				)
			}
		}
	}

	if len(report.Blockers) == 0 {
		report.Verdict = adoptionReview
	}

	return report
}
