package adminexecutor

import (
	"context"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"poli-redi-api/internal/repositories"
)

type institutionalJWKSConfig struct {
	tenantID string
	issuer   string
	audience string
	jwksURL  string
}

type institutionalJWKSLoader func(
	context.Context,
	[]string,
) (keyfunc.Keyfunc, error)

func buildInstitutionalJWKSConfig(
	tenantID string,
	executorClientID string,
	publicAPIClientID string,
) (institutionalJWKSConfig, error) {
	empty := institutionalJWKSConfig{}

	tenant, err := repositories.NormalizeEntraTenantID(
		tenantID,
	)
	if err != nil {
		return empty, ErrUnavailable
	}

	executor, err := repositories.NormalizeEntraTenantID(
		executorClientID,
	)
	if err != nil {
		return empty, ErrUnavailable
	}

	publicAPI, err := repositories.NormalizeEntraTenantID(
		publicAPIClientID,
	)
	if err != nil || strings.EqualFold(executor, publicAPI) {
		return empty, ErrUnavailable
	}

	base := "https://login.microsoftonline.com/" + tenant

	return institutionalJWKSConfig{
		tenantID: tenant,
		issuer:   base + "/v2.0",
		audience: executor,
		jwksURL:  base + "/discovery/v2.0/keys",
	}, nil
}

// NewInstitutionalJWKSVerifier usa exclusivamente el
// endpoint institucional construido a partir del tenant.
//
// lifetime debe durar toda la vida del proceso aislado.
// Al cancelar lifetime termina la actualización de JWKS.
//
// El proceso HTTP ordinario NO debe llamar esta función.
func NewInstitutionalJWKSVerifier(
	lifetime context.Context,
	tenantID string,
	executorClientID string,
	publicAPIClientID string,
	authorizedClientID string,
) (*EntraJWTVerifier, error) {
	return newInstitutionalJWKSVerifierWithLoader(
		lifetime,
		tenantID,
		executorClientID,
		publicAPIClientID,
		authorizedClientID,
		keyfunc.NewDefaultCtx,
	)
}

// Variante con inyección de dependencias para pruebas
// sin tráfico de red ni credenciales institucionales.
func newInstitutionalJWKSVerifierWithLoader(
	lifetime context.Context,
	tenantID string,
	executorClientID string,
	publicAPIClientID string,
	authorizedClientID string,
	load institutionalJWKSLoader,
) (*EntraJWTVerifier, error) {
	if lifetime == nil || lifetime.Err() != nil ||
		load == nil {
		return nil, ErrUnavailable
	}

	cfg, err := buildInstitutionalJWKSConfig(
		tenantID,
		executorClientID,
		publicAPIClientID,
	)
	if err != nil {
		return nil, ErrUnavailable
	}

	keys, err := load(
		lifetime,
		[]string{cfg.jwksURL},
	)
	if err != nil || keys == nil {
		return nil, ErrUnavailable
	}

	verifier, err := NewEntraJWTVerifier(
		cfg.tenantID,
		cfg.issuer,
		cfg.audience,
		authorizedClientID,
		keys.KeyfuncCtx(lifetime),
	)
	if err != nil {
		return nil, ErrUnavailable
	}

	return verifier, nil
}
