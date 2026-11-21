package adminbridge

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"poli-redi-api/internal/models"
)

func TestSEC006PrivateHTTPBusinessErrors(t *testing.T) {
	cases := []struct {
		status   int
		expected error
	}{
		{400, ErrInvalidRequest},
		{401, ErrUnauthenticated},
		{403, ErrForbidden},
		{404, ErrNotFound},
		{409, ErrConflict},
		{503, ErrUnavailable},
		{502, ErrUnavailable},
		{302, ErrUnavailable},
	}

	for _, tc := range cases {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			client, err := NewPrivateExecutorHTTPClient(
				privateTestURL,
				privateTransportFunc(func(
					req *http.Request,
				) (*http.Response, error) {
					return privateResponse(
						tc.status,
						"application/json",
						`{"error":"PRIVATE_ERROR_MESSAGE"}`,
					), nil
				}),
			)
			if err != nil {
				t.Fatal(err)
			}

			state := true
			_, err = client.ChangeRole(
				context.Background(),
				"header.payload.signature",
				9,
				models.AdminUserRoleRequest{
					IsAdmin: &state,
					Reason:  "Cambio autorizado",
				},
			)

			if !errors.Is(err, tc.expected) {
				t.Fatalf(
					"HTTP %d: recibido %v",
					tc.status, err,
				)
			}

			if err != nil &&
				err.Error() == "PRIVATE_ERROR_MESSAGE" {
				t.Fatal("error remoto expuesto")
			}
		})
	}
}

func TestSEC006BridgePreservesBusinessErrors(t *testing.T) {
	cases := []struct {
		source   error
		expected error
	}{
		{ErrNotFound, ErrNotFound},
		{ErrConflict, ErrConflict},
		{errors.New("PRIVATE_INTERNAL"), ErrUnavailable},
	}

	for _, tc := range cases {
		exchanger := &fakeExchanger{
			result: "delegated.jwt.signature",
		}
		client := &fakeClient{err: tc.source}

		bridge, err := New(exchanger, client)
		if err != nil {
			t.Fatal(err)
		}

		state := true
		_, err = bridge.ChangeAccess(
			context.Background(),
			"original.jwt.signature",
			9,
			models.AdminUserAccessRequest{
				IsBlocked: &state,
				Reason:    "Bloqueo autorizado",
			},
		)

		if !errors.Is(err, tc.expected) {
			t.Fatalf(
				"error esperado %v; recibido %v",
				tc.expected, err,
			)
		}
	}
}
