package adminexecutor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"reflect"
	"testing"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

const (
	executorClientID  = "d1234567-1234-4234-8234-123456789abc"
	publicAPIClientID = "e1234567-1234-4234-8234-123456789abc"
)

func makeTestJWK(
	key *rsa.PublicKey,
	kid string,
) map[string]string {
	return map[string]string{
		"kty": "RSA",
		"use": "sig",
		"alg": "RS256",
		"kid": kid,
		"n": base64.RawURLEncoding.EncodeToString(
			key.N.Bytes(),
		),
		"e": base64.RawURLEncoding.EncodeToString(
			big.NewInt(int64(key.E)).Bytes(),
		),
	}
}

func signJWTWithKID(
	t *testing.T,
	privateKey *rsa.PrivateKey,
	kid string,
) string {
	t.Helper()

	claims := validEntraClaims()
	claims.Audience = jwt.ClaimStrings{executorClientID}

	token := jwt.NewWithClaims(
		jwt.SigningMethodRS256,
		claims,
	)
	token.Header["kid"] = kid

	raw, err := token.SignedString(privateKey)
	if err != nil {
		t.Fatal(err)
	}

	return raw
}

func TestInstitutionalJWKSConfiguration(t *testing.T) {
	cfg, err := buildInstitutionalJWKSConfig(
		testTenant,
		executorClientID,
		publicAPIClientID,
	)
	if err != nil {
		t.Fatal(err)
	}

	expectedURL := "https://login.microsoftonline.com/" +
		testTenant + "/discovery/v2.0/keys"

	if cfg.jwksURL != expectedURL ||
		cfg.issuer != testIssuer ||
		cfg.audience != executorClientID {
		t.Fatalf("configuracion incorrecta: %+v", cfg)
	}

	cases := []struct {
		name      string
		tenant    string
		executor  string
		publicAPI string
	}{
		{
			"tenant_invalido",
			"otro-tenant",
			executorClientID,
			publicAPIClientID,
		},
		{
			"misma_audiencia",
			testTenant,
			publicAPIClientID,
			publicAPIClientID,
		},
		{
			"ejecutor_sin_guid",
			testTenant,
			"api://executor",
			publicAPIClientID,
		},
		{
			"api_publica_sin_guid",
			testTenant,
			executorClientID,
			"",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildInstitutionalJWKSConfig(
				tc.tenant,
				tc.executor,
				tc.publicAPI,
			)

			if !errors.Is(err, ErrUnavailable) {
				t.Fatalf(
					"configuracion insegura aceptada: %v",
					err,
				)
			}
		})
	}
}

func TestInstitutionalJWKSSelectsCorrectKID(t *testing.T) {
	key1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	key2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	jwks, err := json.Marshal(map[string]any{
		"keys": []map[string]string{
			makeTestJWK(&key1.PublicKey, "key-one"),
			makeTestJWK(&key2.PublicKey, "key-two"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var actualURLs []string

	load := func(
		ctx context.Context,
		urls []string,
	) (keyfunc.Keyfunc, error) {
		actualURLs = append(actualURLs, urls...)
		return keyfunc.NewJWKSetJSON(jwks)
	}

	verifier, err := newInstitutionalJWKSVerifierWithLoader(
		context.Background(),
		testTenant,
		executorClientID,
		publicAPIClientID,
		testAuthorizedClientID,
		load,
	)
	if err != nil {
		t.Fatal(err)
	}

	expectedURLs := []string{
		"https://login.microsoftonline.com/" +
			testTenant + "/discovery/v2.0/keys",
	}

	if !reflect.DeepEqual(actualURLs, expectedURLs) {
		t.Fatalf(
			"URLs JWKS inesperadas: %v",
			actualURLs,
		)
	}

	tests := []struct {
		name       string
		signingKey *rsa.PrivateKey
		kid        string
		valid      bool
	}{
		{
			"primera_clave",
			key1, "key-one", true,
		},
		{
			"segunda_clave",
			key2, "key-two", true,
		},
		{
			"kid_desconocido",
			key1, "unknown", false,
		},
		{
			"kid_suplantado",
			key1, "key-two", false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			token := signJWTWithKID(
				t,
				tc.signingKey,
				tc.kid,
			)

			identity, err := verifier.Verify(
				context.Background(),
				token,
			)

			if tc.valid {
				if err != nil ||
					identity.OID != testOID ||
					identity.TenantID != testTenant {
					t.Fatalf(
						"token valido rechazado: %v",
						err,
					)
				}
			} else if !errors.Is(
				err, ErrUnauthenticated,
			) {
				t.Fatalf(
					"token con kid invalido aceptado: %v",
					err,
				)
			}
		})
	}

	t.Run("audiencia_publica_rechazada", func(t *testing.T) {
		claims := validEntraClaims()
		claims.Audience = jwt.ClaimStrings{
			publicAPIClientID,
		}

		token := jwt.NewWithClaims(
			jwt.SigningMethodRS256,
			claims,
		)
		token.Header["kid"] = "key-one"

		raw, err := token.SignedString(key1)
		if err != nil {
			t.Fatal(err)
		}

		_, err = verifier.Verify(
			context.Background(),
			raw,
		)

		if !errors.Is(err, ErrUnauthenticated) {
			t.Fatal("token destinado a API publica aceptado")
		}
	})
}

func TestInstitutionalJWKSFailsClosed(t *testing.T) {
	failedLoader := func(
		ctx context.Context,
		urls []string,
	) (keyfunc.Keyfunc, error) {
		return nil, errors.New("JWKS no disponible")
	}

	_, err := newInstitutionalJWKSVerifierWithLoader(
		context.Background(),
		testTenant,
		executorClientID,
		publicAPIClientID,
		testAuthorizedClientID,
		failedLoader,
	)

	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("JWKS ausente aceptado: %v", err)
	}

	ctx, cancel := context.WithCancel(
		context.Background(),
	)
	cancel()

	_, err = newInstitutionalJWKSVerifierWithLoader(
		ctx,
		testTenant,
		executorClientID,
		publicAPIClientID,
		testAuthorizedClientID,
		failedLoader,
	)

	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("contexto cancelado aceptado: %v", err)
	}
}
