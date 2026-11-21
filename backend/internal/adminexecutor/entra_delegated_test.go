package adminexecutor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestEntraDelegatedAuthorization(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	verifier, err := NewEntraJWTVerifier(
		testTenant,
		testIssuer,
		testAudience,
		testAuthorizedClientID,
		func(token *jwt.Token) (any, error) {
			return &key.PublicKey, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		change func(*entraJWTClaims)
		accept bool
	}{
		{
			name:   "cliente_y_scope_validos",
			accept: true,
		},
		{
			name: "varios_scopes_validos",
			change: func(c *entraJWTClaims) {
				c.Scopes = "User.Read PoliREDI.Admin.Execute"
			},
			accept: true,
		},
		{
			name: "azp_ausente",
			change: func(c *entraJWTClaims) {
				c.AuthorizedParty = ""
			},
		},
		{
			name: "azp_ajeno",
			change: func(c *entraJWTClaims) {
				c.AuthorizedParty = otherOID
			},
		},
		{
			name: "scope_ausente",
			change: func(c *entraJWTClaims) {
				c.Scopes = ""
			},
		},
		{
			name: "scope_insuficiente",
			change: func(c *entraJWTClaims) {
				c.Scopes = "User.Read"
			},
		},
		{
			name: "scope_prefijo_falso",
			change: func(c *entraJWTClaims) {
				c.Scopes = "PoliREDI.Admin.ExecuteExtra"
			},
		},
		{
			name: "scope_con_mayusculas_distintas",
			change: func(c *entraJWTClaims) {
				c.Scopes = "poliredi.admin.execute"
			},
		},
		{
			name: "token_app_only",
			change: func(c *entraJWTClaims) {
				c.TokenType = "app"
			},
		},
		{
			name: "version_v1",
			change: func(c *entraJWTClaims) {
				c.Version = "1.0"
			},
		},
		{
			name: "version_ausente",
			change: func(c *entraJWTClaims) {
				c.Version = ""
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims := validEntraClaims()
			if tc.change != nil {
				tc.change(&claims)
			}

			raw := signTestEntraToken(
				t,
				key,
				jwt.SigningMethodRS256,
				claims,
				true,
			)

			identity, err := verifier.Verify(
				context.Background(),
				raw,
			)

			if tc.accept {
				if err != nil ||
					identity.TenantID != testTenant ||
					identity.OID != testOID {
					t.Fatalf(
						"token autorizado rechazado: %v",
						err,
					)
				}
				return
			}

			if !errors.Is(err, ErrUnauthenticated) {
				t.Fatalf(
					"token no autorizado aceptado: %+v %v",
					identity, err,
				)
			}
		})
	}
}
