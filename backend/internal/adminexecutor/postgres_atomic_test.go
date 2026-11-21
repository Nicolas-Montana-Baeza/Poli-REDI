package adminexecutor

import (
	"errors"
	"testing"
	"time"

	"poli-redi-api/internal/models"
)

const atomicTestReason = "Cambio administrativo autorizado"

func validAtomicRoleResult() models.AdminUserRoleResult {
	return models.AdminUserRoleResult{
		User: models.LocalAuthUser{
			ID:      9,
			IsAdmin: true,
		},
		Audit: models.UserRoleAudit{
			ID:              201,
			ActorUserID:     7,
			TargetUserID:    9,
			PreviousIsAdmin: false,
			NewIsAdmin:      true,
			Reason:          atomicTestReason,
			ChangedAt:       time.Now().UTC(),
		},
	}
}

func validAtomicAccessResult() models.AdminUserAccessResult {
	return models.AdminUserAccessResult{
		User: models.LocalAuthUser{
			ID:        9,
			IsBlocked: true,
		},
		Audit: models.UserAccessAudit{
			ID:                202,
			ActorUserID:       7,
			TargetUserID:      9,
			PreviousIsBlocked: false,
			NewIsBlocked:      true,
			Reason:            atomicTestReason,
			ChangedAt:         time.Now().UTC(),
		},
	}
}

func TestAtomicRoleSnapshotValidation(t *testing.T) {
	valid := validAtomicRoleResult()

	if err := validateRoleSnapshot(
		valid, 7, 9, true, atomicTestReason,
	); err != nil {
		t.Fatalf("snapshot valido rechazado: %v", err)
	}

	cases := map[string]func(*models.AdminUserRoleResult){
		"usuario_incorrecto": func(r *models.AdminUserRoleResult) {
			r.User.ID = 10
		},
		"estado_incorrecto": func(r *models.AdminUserRoleResult) {
			r.User.IsAdmin = false
		},
		"auditoria_ausente": func(r *models.AdminUserRoleResult) {
			r.Audit.ID = 0
		},
		"actor_incorrecto": func(r *models.AdminUserRoleResult) {
			r.Audit.ActorUserID = 8
		},
		"objetivo_incorrecto": func(r *models.AdminUserRoleResult) {
			r.Audit.TargetUserID = 10
		},
		"sin_cambio_real": func(r *models.AdminUserRoleResult) {
			r.Audit.PreviousIsAdmin = true
		},
		"motivo_distinto": func(r *models.AdminUserRoleResult) {
			r.Audit.Reason = "Otro motivo"
		},
		"fecha_ausente": func(r *models.AdminUserRoleResult) {
			r.Audit.ChangedAt = time.Time{}
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			result := valid
			mutate(&result)

			err := validateRoleSnapshot(
				result, 7, 9, true, atomicTestReason,
			)

			if !errors.Is(err, ErrUnavailable) {
				t.Fatalf(
					"snapshot invalido aceptado: %v", err,
				)
			}
		})
	}
}

func TestAtomicAccessSnapshotValidation(t *testing.T) {
	valid := validAtomicAccessResult()

	if err := validateAccessSnapshot(
		valid, 7, 9, true, atomicTestReason,
	); err != nil {
		t.Fatalf("snapshot valido rechazado: %v", err)
	}

	cases := map[string]func(*models.AdminUserAccessResult){
		"usuario_incorrecto": func(r *models.AdminUserAccessResult) {
			r.User.ID = 10
		},
		"estado_incorrecto": func(r *models.AdminUserAccessResult) {
			r.User.IsBlocked = false
		},
		"auditoria_ausente": func(r *models.AdminUserAccessResult) {
			r.Audit.ID = 0
		},
		"actor_incorrecto": func(r *models.AdminUserAccessResult) {
			r.Audit.ActorUserID = 8
		},
		"sin_cambio_real": func(r *models.AdminUserAccessResult) {
			r.Audit.PreviousIsBlocked = true
		},
		"motivo_distinto": func(r *models.AdminUserAccessResult) {
			r.Audit.Reason = "Otro motivo"
		},
		"fecha_ausente": func(r *models.AdminUserAccessResult) {
			r.Audit.ChangedAt = time.Time{}
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			result := valid
			mutate(&result)

			err := validateAccessSnapshot(
				result, 7, 9, true, atomicTestReason,
			)

			if !errors.Is(err, ErrUnavailable) {
				t.Fatalf(
					"snapshot invalido aceptado: %v", err,
				)
			}
		})
	}
}

func TestAtomicSnapshotStrictJSON(t *testing.T) {
	cases := []string{
		"",
		"null",
		`{"user":{},"audit":{},"unknown":true}`,
		`{"user":{},"audit":{}} {"extra":true}`,
	}

	for _, raw := range cases {
		var result models.AdminUserRoleResult

		err := decodeAtomicSnapshot(
			[]byte(raw), &result,
		)

		if err == nil {
			// JSON null es sintacticamente valido;
			// su contenido debe fallar en la fase semantica.
			err = validateRoleSnapshot(
				result, 7, 9, true, atomicTestReason,
			)
		}

		if !errors.Is(err, ErrUnavailable) {
			t.Fatalf(
				"respuesta invalida aceptada: %q",
				raw,
			)
		}
	}
}
