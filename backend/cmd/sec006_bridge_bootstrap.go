package main

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"poli-redi-api/internal/adminbridge"
)

// newSEC006BridgeFromEnv no accede a PostgreSQL.
// Todos los errores de configuracion se devuelven saneados.
func newSEC006BridgeFromEnv(
	getenv func(string) string,
) (*adminbridge.Bridge, error) {
	if getenv == nil {
		return nil, adminbridge.ErrUnavailable
	}

	if strings.EqualFold(
		strings.TrimSpace(getenv("DEV_AUTH_ENABLED")),
		"true",
	) {
		return nil, adminbridge.ErrUnavailable
	}

	tenant := strings.TrimSpace(getenv("ENTRA_TENANT_ID"))
	publicClient := strings.TrimSpace(getenv("ENTRA_API_CLIENT_ID"))
	executorClient := strings.TrimSpace(
		getenv("SEC006_EXECUTOR_API_CLIENT_ID"),
	)
	secret := getenv("SEC006_OBO_CLIENT_SECRET")
	rawURL := strings.TrimSpace(
		getenv("SEC006_EXECUTOR_HTTPS_URL"),
	)
	caFile := strings.TrimSpace(
		getenv("SEC006_EXECUTOR_TLS_CA_FILE"),
	)

	if tenant == "" ||
		publicClient == "" ||
		executorClient == "" ||
		strings.TrimSpace(secret) == "" ||
		rawURL == "" ||
		!filepath.IsAbs(caFile) {
		return nil, adminbridge.ErrUnavailable
	}

	endpoint, err := url.Parse(rawURL)
	if err != nil ||
		endpoint.Scheme != "https" ||
		endpoint.Port() == "" {
		return nil, adminbridge.ErrUnavailable
	}

	// El ejecutor actual solo escucha en loopback.
	ip := net.ParseIP(endpoint.Hostname())
	if ip == nil || !ip.IsLoopback() {
		return nil, adminbridge.ErrUnavailable
	}

	pemData, err := os.ReadFile(filepath.Clean(caFile))
	if err != nil {
		return nil, adminbridge.ErrUnavailable
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pemData) {
		return nil, adminbridge.ErrUnavailable
	}

	transport := &http.Transport{
		Proxy: nil,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			RootCAs:    roots,
		},
		ForceAttemptHTTP2: true,
	}

	exchanger, err := adminbridge.NewEntraOBOExchanger(
		tenant,
		publicClient,
		executorClient,
		secret,
		nil,
	)
	if err != nil {
		return nil, adminbridge.ErrUnavailable
	}

	client, err := adminbridge.NewPrivateExecutorHTTPClient(
		rawURL, transport,
	)
	if err != nil {
		return nil, adminbridge.ErrUnavailable
	}

	bridge, err := adminbridge.New(exchanger, client)
	if err != nil {
		return nil, adminbridge.ErrUnavailable
	}

	return bridge, nil
}
