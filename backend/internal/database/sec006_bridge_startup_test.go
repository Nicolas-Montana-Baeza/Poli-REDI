package database

import "testing"

func TestSEC006BridgeStartupState(t *testing.T) {
	valid := sec006BridgeState{
		sessionUser:    "poliredi_app",
		activeUser:     "poliredi_app",
		roleFunction:   true,
		accessFunction: true,
	}

	if !valid.valid() {
		t.Fatal("configuracion segura rechazada")
	}

	cases := map[string]func(*sec006BridgeState){
		"login_privilegiado": func(s *sec006BridgeState) {
			s.sessionUser = "poliredi_owner"
		},
		"rol_activo_alterado": func(s *sec006BridgeState) {
			s.activeUser = "poliredi_admin_operator"
		},
		"funcion_rol_ausente": func(s *sec006BridgeState) {
			s.roleFunction = false
		},
		"funcion_acceso_ausente": func(s *sec006BridgeState) {
			s.accessFunction = false
		},
		"escritura_rol": func(s *sec006BridgeState) {
			s.canWriteRole = true
		},
		"escritura_bloqueo": func(s *sec006BridgeState) {
			s.canWriteAccess = true
		},
		"escritura_tenant": func(s *sec006BridgeState) {
			s.canWriteTenant = true
		},
		"escritura_oid": func(s *sec006BridgeState) {
			s.canWriteOID = true
		},
		"ejecutar_funcion_rol": func(s *sec006BridgeState) {
			s.canExecuteRole = true
		},
		"ejecutar_funcion_acceso": func(s *sec006BridgeState) {
			s.canExecuteAccess = true
		},
	}

	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			state := valid
			mutate(&state)

			if state.valid() {
				t.Fatal("configuracion insegura aceptada")
			}
		})
	}
}
