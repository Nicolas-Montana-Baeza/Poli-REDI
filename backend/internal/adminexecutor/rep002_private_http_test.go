package adminexecutor

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"poli-redi-api/internal/models"
)

func TestREP002PrivatePath(t *testing.T) {
	cases := []struct {
		path string
		want int
	}{
		{"/internal/sec006/admin/users/12/infractions", 12},
		{"/internal/sec006/admin/users/0/infractions", 0},
		{"/internal/sec006/admin/users/x/infractions", 0},
		{"/internal/sec006/admin/users/12/role", 0},
		{"/api/admin/users/12/infractions", 0},
	}

	for _, tc := range cases {
		got, ok := rep002PrivateTarget(tc.path)
		if (tc.want > 0) != ok || got != tc.want {
			t.Fatalf("%q: id=%d ok=%v", tc.path, got, ok)
		}
	}
}

func TestREP002PrivateHTTPFailsClosed(t *testing.T) {
	handler := &privateHTTPHandler{}

	cases := []struct {
		method string
		path   string
		status int
	}{
		{
			http.MethodGet,
			"/internal/sec006/admin/users/12/infractions",
			http.StatusServiceUnavailable,
		},
		{
			http.MethodPost,
			"/internal/sec006/admin/users/12/infractions",
			http.StatusServiceUnavailable,
		},
		{
			http.MethodDelete,
			"/internal/sec006/admin/users/12/infractions",
			http.StatusMethodNotAllowed,
		},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set(
			"Authorization", "Bearer abc.def.ghi",
		)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != tc.status {
			t.Fatalf(
				"%s %s: got %d, want %d",
				tc.method, tc.path,
				rec.Code, tc.status,
			)
		}
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/internal/sec006/admin/users/12/infractions",
		nil,
	)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: got %d", rec.Code)
	}
}

func TestREP002Validation(t *testing.T) {
	if validREP002Reason("breve") {
		t.Fatal("motivo demasiado corto")
	}
	if !validREP002Reason(
		"Motivo administrativo documentado",
	) {
		t.Fatal("motivo valido rechazado")
	}

	s := &Service{}
	_, err := s.CreateInfraction(
		nil, "", 0,
		models.AdminCreateInfractionRequest{Reason: "breve"},
	)
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("error inesperado: %v", err)
	}
}
