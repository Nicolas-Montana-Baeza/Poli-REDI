package main

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"

	"poli-redi-api/internal/repositories"
)

const executorLogin = "poliredi_admin_executor_login"

var errConfiguration = errors.New(
	"SEC006: configuracion de ejecutor invalida",
)

type config struct {
	databaseURL      string
	tenantID         string
	publicClientID   string
	executorClientID string
	listenAddr       string
	tlsCertFile      string
	tlsKeyFile       string
}

func loadConfig(getenv func(string) string) (config, error) {
	var c config

	if getenv == nil {
		return c, errConfiguration
	}

	// El ejecutor nunca acepta la conexion de la API publica.
	if strings.TrimSpace(getenv("DATABASE_URL")) != "" {
		return c, errConfiguration
	}

	devAuth := strings.ToLower(
		strings.TrimSpace(getenv("DEV_AUTH_ENABLED")),
	)
	if devAuth != "" && devAuth != "false" && devAuth != "0" {
		return c, errConfiguration
	}

	var err error

	c.tenantID, err = repositories.NormalizeEntraTenantID(
		strings.TrimSpace(getenv("ENTRA_TENANT_ID")),
	)
	if err != nil {
		return config{}, errConfiguration
	}

	c.publicClientID, err = repositories.NormalizeEntraTenantID(
		strings.TrimSpace(getenv("ENTRA_PUBLIC_API_CLIENT_ID")),
	)
	if err != nil {
		return config{}, errConfiguration
	}

	c.executorClientID, err = repositories.NormalizeEntraTenantID(
		strings.TrimSpace(getenv("ENTRA_EXECUTOR_CLIENT_ID")),
	)
	if err != nil ||
		c.executorClientID == c.publicClientID {
		return config{}, errConfiguration
	}

	c.databaseURL = strings.TrimSpace(
		getenv("SEC006_EXECUTOR_DATABASE_URL"),
	)

	if err := validateExecutorDatabaseURL(
		c.databaseURL,
		getenv("SEC006_ALLOW_INSECURE_DB_LOOPBACK") == "1",
	); err != nil {
		return config{}, errConfiguration
	}

	c.listenAddr = strings.TrimSpace(
		getenv("SEC006_LISTEN_ADDR"),
	)
	if c.listenAddr == "" {
		c.listenAddr = "127.0.0.1:3206"
	}

	host, portText, err := net.SplitHostPort(c.listenAddr)
	if err != nil {
		return config{}, errConfiguration
	}

	ip := net.ParseIP(host)
	port, err := strconv.Atoi(portText)

	if ip == nil || !ip.IsLoopback() ||
		port < 1 || port > 65535 {
		return config{}, errConfiguration
	}

	c.tlsCertFile = strings.TrimSpace(
		getenv("SEC006_TLS_CERT_FILE"),
	)
	c.tlsKeyFile = strings.TrimSpace(
		getenv("SEC006_TLS_KEY_FILE"),
	)

	if c.tlsCertFile == "" ||
		c.tlsKeyFile == "" ||
		c.tlsCertFile == c.tlsKeyFile {
		return config{}, errConfiguration
	}

	return c, nil
}

func validateExecutorDatabaseURL(
	raw string,
	allowInsecureLoopback bool,
) error {
	u, err := url.Parse(raw)
	if err != nil ||
		(u.Scheme != "postgres" &&
			u.Scheme != "postgresql") ||
		u.Opaque != "" ||
		u.Fragment != "" ||
		u.Hostname() == "" ||
		u.Path == "" ||
		u.Path == "/" ||
		u.User == nil ||
		u.User.Username() != executorLogin {
		return errConfiguration
	}

	password, present := u.User.Password()
	if !present || password == "" {
		return errConfiguration
	}

	port, err := strconv.Atoi(u.Port())
	if err != nil || port < 1 || port > 65535 {
		return errConfiguration
	}

	q := u.Query()
	for name, values := range q {
		if len(values) != 1 {
			return errConfiguration
		}
		switch name {
		case "sslmode", "sslrootcert", "connect_timeout":
		default:
			return errConfiguration
		}
	}

	mode := q.Get("sslmode")

	if mode == "verify-full" {
		return nil
	}

	ip := net.ParseIP(u.Hostname())

	if mode == "disable" &&
		allowInsecureLoopback &&
		ip != nil && ip.IsLoopback() {
		return nil
	}

	return errConfiguration
}
