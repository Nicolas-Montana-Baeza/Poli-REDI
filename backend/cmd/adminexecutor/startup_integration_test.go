//go:build integration

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"poli-redi-api/internal/adminexecutor"
)

type startupRejectVerifier struct{}

func (startupRejectVerifier) Verify(
	ctx context.Context,
	token string,
) (adminexecutor.Identity, error) {
	return adminexecutor.Identity{},
		errors.New("JWT de prueba rechazado")
}

func startupTestCertificate(
	t *testing.T,
) (string, string, []byte) {
	t.Helper()

	key, err := ecdsa.GenerateKey(
		elliptic.P256(), rand.Reader,
	)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()

	cert := &x509.Certificate{
		SerialNumber: big.NewInt(206),
		Subject: pkix.Name{
			CommonName: "SEC006 localhost test",
		},
		NotBefore: now.Add(-time.Minute),
		NotAfter:  now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature |
			x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},
		BasicConstraintsValid: true,
		IsCA:                  true,
		IPAddresses: []net.IP{
			net.ParseIP("127.0.0.1"),
		},
	}

	der, err := x509.CreateCertificate(
		rand.Reader,
		cert, cert,
		&key.PublicKey,
		key,
	)
	if err != nil {
		t.Fatal(err)
	}

	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	certPEM := pem.EncodeToMemory(
		&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: der,
		},
	)

	keyPEM := pem.EncodeToMemory(
		&pem.Block{
			Type:  "PRIVATE KEY",
			Bytes: keyDER,
		},
	)

	dir := t.TempDir()
	certPath := filepath.Join(dir, "server.crt")
	keyPath := filepath.Join(dir, "server.key")

	if err := os.WriteFile(
		certPath, certPEM, 0600,
	); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		keyPath, keyPEM, 0600,
	); err != nil {
		t.Fatal(err)
	}

	return certPath, keyPath, certPEM
}

func TestSEC006ExecutorRealStartupTLS(t *testing.T) {
	if os.Getenv("POLIREDI_3C_ISOLATED") != "1" ||
		os.Getenv("POLIREDI_SEC006_EPHEMERAL") != "1" ||
		os.Getenv("POLIREDI_SEC006_EXECUTOR_EPHEMERAL") != "1" {
		t.Skip("requiere entorno PostgreSQL efimero")
	}

	t.Setenv("DEV_AUTH_ENABLED", "false")

	rawExecutor := os.Getenv(
		"SEC006_EXECUTOR_DATABASE_URL",
	)
	rawPublic := os.Getenv("DATABASE_URL")

	executorURL, err := url.Parse(rawExecutor)
	if err != nil {
		t.Fatal("URL del ejecutor invalida")
	}

	publicURL, err := url.Parse(rawPublic)
	if err != nil {
		t.Fatal("URL de la API invalida")
	}

	if executorURL.Hostname() != "127.0.0.1" ||
		publicURL.Hostname() != "127.0.0.1" ||
		executorURL.Port() == "" ||
		executorURL.Port() != publicURL.Port() ||
		executorURL.Path != "/poliredi" ||
		executorURL.User == nil ||
		executorURL.User.Username() != executorLogin {
		t.Fatal("se requiere PostgreSQL efimero aislado")
	}

	certPath, keyPath, certPEM :=
		startupTestCertificate(t)

	env := validEnv()
	env["SEC006_EXECUTOR_DATABASE_URL"] = rawExecutor
	env["SEC006_ALLOW_INSECURE_DB_LOOPBACK"] = "1"
	env["SEC006_TLS_CERT_FILE"] = certPath
	env["SEC006_TLS_KEY_FILE"] = keyPath

	cfg, err := configFromMap(env)
	if err != nil {
		t.Fatalf("configuracion efimera: %v", err)
	}

	listener, err := net.Listen(
		"tcp", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	defer cancel()

	factoryCalls := 0

	factory := func(
		ctx context.Context,
		tenant, executorID, publicID, authorizedID string,
	) (adminexecutor.Verifier, error) {
		factoryCalls++

		if tenant != cfg.tenantID ||
			executorID != cfg.executorClientID ||
			publicID != cfg.publicClientID ||
			authorizedID != cfg.publicClientID {
			return nil, errors.New(
				"configuracion del verificador inesperada",
			)
		}

		return startupRejectVerifier{}, nil
	}

	done := make(chan error, 1)

	go func() {
		done <- runWithVerifier(
			ctx, cfg, factory, listener,
		)
	}()

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(certPEM) {
		t.Fatal("certificado de prueba invalido")
	}

	client := &http.Client{
		Timeout: 2 * time.Second,
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS13,
				RootCAs:    roots,
			},
		},
	}

	endpoint := "https://" +
		listener.Addr().String() +
		"/internal/sec006/admin/users/999999/role"

	deadline := time.Now().Add(8 * time.Second)

	for {
		select {
		case err := <-done:
			t.Fatalf(
				"ejecutor termino antes de iniciar: %v", err,
			)
		default:
		}

		request, err := http.NewRequestWithContext(
			ctx,
			http.MethodPatch,
			endpoint,
			strings.NewReader(
				`{"isAdmin":true,"reason":"Prueba de arranque"}`,
			),
		)
		if err != nil {
			t.Fatal(err)
		}

		request.Header.Set(
			"Authorization",
			"Bearer header.payload.signature",
		)
		request.Header.Set(
			"Content-Type", "application/json",
		)

		response, err := client.Do(request)
		if err != nil {
			if time.Now().After(deadline) {
				t.Fatalf(
					"HTTPS del ejecutor no disponible: %v",
					err,
				)
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}

		response.Body.Close()

		if response.TLS == nil ||
			response.TLS.Version != tls.VersionTLS13 {
			t.Fatal("TLS 1.3 no negociado")
		}

		if response.StatusCode !=
			http.StatusUnauthorized {
			t.Fatalf(
				"JWT rechazado con HTTP %d",
				response.StatusCode,
			)
		}
		break
	}

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("cierre del ejecutor: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ejecutor no termino tras cancelacion")
	}

	if factoryCalls != 1 {
		t.Fatalf(
			"verificador creado %d veces",
			factoryCalls,
		)
	}

	t.Log(
		"SEC-006 S5D4B2F2E2B: EXECUTOR STARTUP TLS PASS",
	)
}
