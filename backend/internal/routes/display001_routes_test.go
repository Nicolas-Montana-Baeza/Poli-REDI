package routes

import "testing"

func TestDISPLAY001FailClosedRoute(t *testing.T) {
	t.Setenv("DISPLAY001_ENABLED", "")
	routes := routeSetForScope(t, "mvp3")
	if routes["GET /api/public/schedule"] {
		t.Fatal("DISPLAY-001 expuesto sin activación explícita")
	}
}

func TestDISPLAY001RequiresExactFlag(t *testing.T) {
	t.Setenv("DISPLAY001_ENABLED", "TRUE")
	routes := routeSetForScope(t, "mvp3")
	if routes["GET /api/public/schedule"] {
		t.Fatal("DISPLAY-001 aceptó flag distinto de true")
	}
}

func TestDISPLAY001EnabledOnlyAddsGET(t *testing.T) {
	t.Setenv("DISPLAY001_ENABLED", "true")
	routes := routeSetForScope(t, "mvp3")
	if !routes["GET /api/public/schedule"] {
		t.Fatal("falta endpoint público DISPLAY-001 habilitado")
	}
	for _, method := range []string{"POST", "PATCH", "DELETE", "PUT"} {
		if routes[method+" /api/public/schedule"] {
			t.Fatalf("DISPLAY-001 permite modificar datos con %s", method)
		}
	}
}
