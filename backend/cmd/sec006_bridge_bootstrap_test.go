package main

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func sec006BootstrapTestEnv(t *testing.T) map[string]string {
	t.Helper()

	server := httptest.NewTLSServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
		}),
	)
	t.Cleanup(server.Close)

	caPath := filepath.Join(t.TempDir(), "executor-ca.pem")
	certificate := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: server.Certificate().Raw,
	})

	if err := os.WriteFile(
		caPath, certificate, 0600,
	); err != nil {
		t.Fatal(err)
	}

	return map[string]string{
		"DEV_AUTH_ENABLED":              "false",
		"ENTRA_TENANT_ID":               "a0000000-0000-4000-8000-0000000024a1",
		"ENTRA_API_CLIENT_ID":           "e0000000-0000-4000-8000-0000000024a1",
		"SEC006_EXECUTOR_API_CLIENT_ID": "d0000000-0000-4000-8000-0000000024a1",
		"SEC006_OBO_CLIENT_SECRET":      "local-test-secret-not-real",
		"SEC006_EXECUTOR_HTTPS_URL":     "https://127.0.0.1:9443",
		"SEC006_EXECUTOR_TLS_CA_FILE":   caPath,
	}
}

func TestSEC006BridgeBootstrapValidConfig(t *testing.T) {
	settings := sec006BootstrapTestEnv(t)

	bridge, err := newSEC006BridgeFromEnv(
		func(key string) string { return settings[key] },
	)

	if err != nil || bridge == nil {
		t.Fatalf("configuracion valida rechazada: %v", err)
	}
}

func TestSEC006BridgeBootstrapRejectsUnsafeConfig(
	t *testing.T,
) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{
			"tenant_ausente",
			"ENTRA_TENANT_ID", "",
		},
		{
			"cliente_publico_ausente",
			"ENTRA_API_CLIENT_ID", "",
		},
		{
			"clientes_iguales",
			"SEC006_EXECUTOR_API_CLIENT_ID",
			"e0000000-0000-4000-8000-0000000024a1",
		},
		{
			"secreto_ausente",
			"SEC006_OBO_CLIENT_SECRET", "",
		},
		{
			"autenticacion_desarrollo",
			"DEV_AUTH_ENABLED", "true",
		},
		{
			"HTTP_no_cifrado",
			"SEC006_EXECUTOR_HTTPS_URL",
			"http://127.0.0.1:9443",
		},
		{
			"host_remoto",
			"SEC006_EXECUTOR_HTTPS_URL",
			"https://example.com:9443",
		},
		{
			"certificado_inexistente",
			"SEC006_EXECUTOR_TLS_CA_FILE",
			"/nonexistent/sec006-ca.pem",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			settings := sec006BootstrapTestEnv(t)
			settings[tc.key] = tc.value

			bridge, err := newSEC006BridgeFromEnv(
				func(key string) string {
					return settings[key]
				},
			)

			if err == nil || bridge != nil {
				t.Fatal("configuracion insegura aceptada")
			}
		})
	}
}
