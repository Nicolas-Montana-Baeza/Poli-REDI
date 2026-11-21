package main

import (
	"net/url"
	"testing"
)

func validEnv() map[string]string {
	return map[string]string{
		"ENTRA_TENANT_ID":            "a0000000-0000-4000-8000-0000000024a1",
		"ENTRA_PUBLIC_API_CLIENT_ID": "e0000000-0000-4000-8000-0000000024a1",
		"ENTRA_EXECUTOR_CLIENT_ID":   "d0000000-0000-4000-8000-0000000024a1",
		"SEC006_EXECUTOR_DATABASE_URL": "postgres://poliredi_admin_executor_login:secret@" +
			"db.internal:5432/poliredi?sslmode=verify-full",
		"SEC006_TLS_CERT_FILE": "/tmp/test-cert.pem",
		"SEC006_TLS_KEY_FILE":  "/tmp/test-key.pem",
	}
}

func configFromMap(values map[string]string) (
	config, error,
) {
	return loadConfig(func(key string) string {
		return values[key]
	})
}

func TestSEC006ExecutorConfigValid(t *testing.T) {
	env := validEnv()

	cfg, err := configFromMap(env)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.listenAddr != "127.0.0.1:3206" ||
		cfg.publicClientID == cfg.executorClientID {
		t.Fatal("configuracion inesperada")
	}

	// Un PostgreSQL local sin TLS solamente se permite
	// mediante una autorizacion explicita de pruebas.
	env["SEC006_EXECUTOR_DATABASE_URL"] =
		"postgres://poliredi_admin_executor_login:secret@" +
			"127.0.0.1:5432/poliredi?sslmode=disable"
	env["SEC006_ALLOW_INSECURE_DB_LOOPBACK"] = "1"

	if _, err := configFromMap(env); err != nil {
		t.Fatalf("loopback efimero rechazado: %v", err)
	}
}

func TestSEC006ExecutorConfigFailsClosed(t *testing.T) {
	cases := []struct {
		name   string
		change func(map[string]string)
	}{
		{
			name: "conexion_publica_presente",
			change: func(e map[string]string) {
				e["DATABASE_URL"] =
					"postgres://poliredi_app:secret@localhost/db"
			},
		},
		{
			name: "auth_desarrollo",
			change: func(e map[string]string) {
				e["DEV_AUTH_ENABLED"] = "true"
			},
		},
		{
			name: "tenant_ausente",
			change: func(e map[string]string) {
				delete(e, "ENTRA_TENANT_ID")
			},
		},
		{
			name: "aplicaciones_iguales",
			change: func(e map[string]string) {
				e["ENTRA_EXECUTOR_CLIENT_ID"] =
					e["ENTRA_PUBLIC_API_CLIENT_ID"]
			},
		},
		{
			name: "rol_postgresql_publico",
			change: func(e map[string]string) {
				e["SEC006_EXECUTOR_DATABASE_URL"] =
					"postgres://poliredi_app:secret@" +
						"db.internal:5432/poliredi?sslmode=verify-full"
			},
		},
		{
			name: "postgresql_remoto_sin_tls",
			change: func(e map[string]string) {
				e["SEC006_EXECUTOR_DATABASE_URL"] =
					"postgres://poliredi_admin_executor_login:secret@" +
						"db.internal:5432/poliredi?sslmode=disable"
				e["SEC006_ALLOW_INSECURE_DB_LOOPBACK"] = "1"
			},
		},
		{
			name: "postgresql_local_sin_autorizacion",
			change: func(e map[string]string) {
				e["SEC006_EXECUTOR_DATABASE_URL"] =
					"postgres://poliredi_admin_executor_login:secret@" +
						"127.0.0.1:5432/poliredi?sslmode=disable"
			},
		},
		{
			name: "parametros_postgresql_peligrosos",
			change: func(e map[string]string) {
				u, _ := url.Parse(
					e["SEC006_EXECUTOR_DATABASE_URL"],
				)
				q := u.Query()
				q.Set("options", "-c search_path=public")
				u.RawQuery = q.Encode()
				e["SEC006_EXECUTOR_DATABASE_URL"] = u.String()
			},
		},
		{
			name: "listener_publico",
			change: func(e map[string]string) {
				e["SEC006_LISTEN_ADDR"] = "0.0.0.0:3206"
			},
		},
		{
			name: "listener_hostname",
			change: func(e map[string]string) {
				e["SEC006_LISTEN_ADDR"] = "localhost:3206"
			},
		},
		{
			name: "sin_certificado",
			change: func(e map[string]string) {
				delete(e, "SEC006_TLS_CERT_FILE")
			},
		},
		{
			name: "sin_clave_tls",
			change: func(e map[string]string) {
				delete(e, "SEC006_TLS_KEY_FILE")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := validEnv()
			tc.change(env)

			if _, err := configFromMap(env); err == nil {
				t.Fatal("configuracion insegura aceptada")
			}
		})
	}
}
