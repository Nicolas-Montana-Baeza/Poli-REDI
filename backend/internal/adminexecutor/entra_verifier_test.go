package adminexecutor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testIssuer             = "https://login.microsoftonline.com/" + testTenant + "/v2.0"
	testAudience           = "api://poliredi-admin-executor-test"
	testAuthorizedClientID = "f1234567-1234-4234-8234-123456789abc"
)

func signTestEntraToken(
	t *testing.T,
	key any,
	method jwt.SigningMethod,
	claims entraJWTClaims,
	includeKID bool,
) string {
	t.Helper()

	token := jwt.NewWithClaims(method, claims)
	if includeKID {
		token.Header["kid"] = "test-rsa-key"
	}

	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func validEntraClaims() entraJWTClaims {
	now := time.Now()

	return entraJWTClaims{
		TID:             testTenant,
		OID:             testOID,
		AuthorizedParty: testAuthorizedClientID,
		Scopes:          "PoliREDI.Admin.Execute",
		Version:         "2.0",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: testIssuer,
			Audience: jwt.ClaimStrings{
				testAudience,
			},
			ExpiresAt: jwt.NewNumericDate(
				now.Add(10 * time.Minute),
			),
			NotBefore: jwt.NewNumericDate(
				now.Add(-time.Minute),
			),
			IssuedAt: jwt.NewNumericDate(
				now.Add(-time.Minute),
			),
		},
	}
}

func TestEntraJWTVerifierCryptographicValidation(t *testing.T) {
	privateKey, err := rsa.GenerateKey(
		rand.Reader, 2048,
	)
	if err != nil {
		t.Fatal(err)
	}

	otherKey, err := rsa.GenerateKey(
		rand.Reader, 2048,
	)
	if err != nil {
		t.Fatal(err)
	}

	verifier, err := NewEntraJWTVerifier(
		testTenant,
		testIssuer,
		testAudience,
		testAuthorizedClientID,
		func(token *jwt.Token) (any, error) {
			return &privateKey.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		change     func(*entraJWTClaims)
		wrongKey   bool
		hmac       bool
		missingKID bool
		valid      bool
	}{
		{
			name:  "firma_RSA_valida",
			valid: true,
		},
		{
			name: "emisor_incorrecto",
			change: func(c *entraJWTClaims) {
				c.Issuer = "https://issuer.example.invalid"
			},
		},
		{
			name: "audiencia_incorrecta",
			change: func(c *entraJWTClaims) {
				c.Audience = jwt.ClaimStrings{
					"api://other-executor",
				}
			},
		},
		{
			name: "tenant_distinto",
			change: func(c *entraJWTClaims) {
				c.TID = otherOID
			},
		},
		{
			name: "oid_ausente",
			change: func(c *entraJWTClaims) {
				c.OID = ""
			},
		},
		{
			name: "exp_ausente",
			change: func(c *entraJWTClaims) {
				c.ExpiresAt = nil
			},
		},
		{
			name: "token_expirado",
			change: func(c *entraJWTClaims) {
				c.ExpiresAt = jwt.NewNumericDate(
					time.Now().Add(-3 * time.Minute),
				)
			},
		},
		{
			name: "nbf_futuro",
			change: func(c *entraJWTClaims) {
				c.NotBefore = jwt.NewNumericDate(
					time.Now().Add(3 * time.Minute),
				)
			},
		},
		{
			name: "iat_futuro",
			change: func(c *entraJWTClaims) {
				c.IssuedAt = jwt.NewNumericDate(
					time.Now().Add(3 * time.Minute),
				)
			},
		},
		{
			name:     "firma_RSA_ajena",
			wrongKey: true,
		},
		{
			name: "algoritmo_HS256",
			hmac: true,
		},
		{
			name:       "kid_ausente",
			missingKID: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			claims := validEntraClaims()
			if tc.change != nil {
				tc.change(&claims)
			}

			var token string
			switch {
			case tc.hmac:
				token = signTestEntraToken(
					t,
					[]byte("secret-for-tests-only"),
					jwt.SigningMethodHS256,
					claims,
					true,
				)
			case tc.wrongKey:
				token = signTestEntraToken(
					t,
					otherKey,
					jwt.SigningMethodRS256,
					claims,
					true,
				)
			default:
				token = signTestEntraToken(
					t,
					privateKey,
					jwt.SigningMethodRS256,
					claims,
					!tc.missingKID,
				)
			}

			identity, err := verifier.Verify(
				context.Background(),
				token,
			)

			if tc.valid {
				if err != nil ||
					identity.TenantID != testTenant ||
					identity.OID != testOID {
					t.Fatalf(
						"JWT valido rechazado: %+v %v",
						identity, err,
					)
				}
				return
			}

			if !errors.Is(err, ErrUnauthenticated) {
				t.Fatalf(
					"JWT invalido aceptado: %+v %v",
					identity, err,
				)
			}
		})
	}
}

func TestEntraJWTVerifierRejectsUnsafeConfiguration(t *testing.T) {
	keyfunc := func(token *jwt.Token) (any, error) {
		return nil, errors.New("sin claves")
	}

	cases := []struct {
		name     string
		tenant   string
		issuer   string
		audience string
	}{
		{
			name:     "tenant_invalido",
			tenant:   "invalid",
			issuer:   testIssuer,
			audience: testAudience,
		},
		{
			name:     "issuer_ajeno",
			tenant:   testTenant,
			issuer:   "https://issuer.example.invalid",
			audience: testAudience,
		},
		{
			name:     "sin_audiencia",
			tenant:   testTenant,
			issuer:   testIssuer,
			audience: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verifier, err := NewEntraJWTVerifier(
				tc.tenant,
				tc.issuer,
				tc.audience,
				testAuthorizedClientID,
				keyfunc,
			)
			if verifier != nil ||
				!errors.Is(err, ErrUnavailable) {
				t.Fatalf(
					"configuracion aceptada: %v", err,
				)
			}
		})
	}

	verifier, err := NewEntraJWTVerifier(
		testTenant, testIssuer, testAudience,
		testAuthorizedClientID, nil,
	)
	if verifier != nil || !errors.Is(err, ErrUnavailable) {
		t.Fatal("verificador sin claves permitido")
	}
}

func TestEntraJWTVerifierConnectsToAuthorization(t *testing.T) {
	t.Setenv("DEV_AUTH_ENABLED", "false")

	privateKey, err := rsa.GenerateKey(
		rand.Reader, 2048,
	)
	if err != nil {
		t.Fatal(err)
	}

	verifier, err := NewEntraJWTVerifier(
		testTenant,
		testIssuer,
		testAudience,
		testAuthorizedClientID,
		func(token *jwt.Token) (any, error) {
			return &privateKey.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	operator := &fakeOperator{}

	service, err := New(
		testTenant,
		verifier,
		fakeDirectory{user: validUser()},
		operator,
	)
	if err != nil {
		t.Fatal(err)
	}

	token := signTestEntraToken(
		t,
		privateKey,
		jwt.SigningMethodRS256,
		validEntraClaims(),
		true,
	)

	id, err := service.ChangeRole(
		context.Background(),
		token,
		Request{
			TargetID: 9,
			State:    true,
			Reason:   "Autorizacion de prueba",
		},
	)
	if err != nil ||
		id != 17 ||
		operator.roleCalls != 1 ||
		operator.lastActor != 7 {
		t.Fatalf(
			"ejecutor rechazo identidad verificada: id=%d err=%v",
			id, err,
		)
	}
}
