package adminexecutor

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"poli-redi-api/internal/repositories"
)

const (
	maxJWTLength       = 16384
	requiredAdminScope = "PoliREDI.Admin.Execute"
)

type entraJWTClaims struct {
	OID             string `json:"oid"`
	TID             string `json:"tid"`
	AuthorizedParty string `json:"azp"`
	Scopes          string `json:"scp"`
	Version         string `json:"ver"`
	TokenType       string `json:"idtyp"`
	jwt.RegisteredClaims
}

// EntraJWTVerifier valida criptograficamente un token institucional.
// El Keyfunc debe proceder del JWKS institucional confiable.
//
// No conecta a PostgreSQL ni otorga permisos administrativos.
type EntraJWTVerifier struct {
	tenantID        string
	issuer          string
	audience        string
	allowedClientID string
	keys            jwt.Keyfunc
}

var _ Verifier = (*EntraJWTVerifier)(nil)

// La audiencia debe corresponder al ejecutor administrativo,
// no reutilizar inadvertidamente la de la API publica.
func NewEntraJWTVerifier(
	tenantID, issuer, audience, allowedClientID string,
	keys jwt.Keyfunc,
) (*EntraJWTVerifier, error) {
	tenant, err := repositories.NormalizeEntraTenantID(tenantID)
	if err != nil || keys == nil {
		return nil, ErrUnavailable
	}

	issuer = strings.TrimSpace(issuer)
	audience = strings.TrimSpace(audience)
	allowedClientID, clientErr :=
		repositories.NormalizeEntraTenantID(allowedClientID)

	expectedIssuer := fmt.Sprintf(
		"https://login.microsoftonline.com/%s/v2.0",
		tenant,
	)

	if issuer != expectedIssuer ||
		clientErr != nil ||
		audience == "" ||
		strings.ContainsAny(audience, " \t\r\n") {
		return nil, ErrUnavailable
	}

	return &EntraJWTVerifier{
		tenantID:        tenant,
		issuer:          issuer,
		audience:        audience,
		allowedClientID: allowedClientID,
		keys:            keys,
	}, nil
}

func (v *EntraJWTVerifier) Verify(
	ctx context.Context,
	tokenString string,
) (Identity, error) {
	empty := Identity{}

	if v == nil || v.keys == nil ||
		ctx == nil || ctx.Err() != nil {
		return empty, ErrUnauthenticated
	}

	tokenString = strings.TrimSpace(tokenString)

	if tokenString == "" || len(tokenString) > maxJWTLength {
		return empty, ErrUnauthenticated
	}

	claims := &entraJWTClaims{}

	keyLookup := func(token *jwt.Token) (any, error) {
		kid, ok := token.Header["kid"].(string)
		if !ok || strings.TrimSpace(kid) == "" {
			return nil, ErrUnauthenticated
		}
		return v.keys(token)
	}

	parsed, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		keyLookup,
		jwt.WithValidMethods([]string{
			jwt.SigningMethodRS256.Alg(),
		}),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(30*time.Second),
	)

	if err != nil || parsed == nil || !parsed.Valid {
		return empty, ErrUnauthenticated
	}

	tenant, oid, err := repositories.NormalizeEntraIdentity(
		claims.TID,
		claims.OID,
	)
	if err != nil || tenant != v.tenantID {
		return empty, ErrUnauthenticated
	}

	if claims.Version != "2.0" ||
		claims.TokenType == "app" ||
		!strings.EqualFold(
			claims.AuthorizedParty,
			v.allowedClientID,
		) ||
		!hasRequiredDelegatedScope(
			claims.Scopes,
			requiredAdminScope,
		) {
		return empty, ErrUnauthenticated
	}

	return Identity{
		TenantID: tenant,
		OID:      oid,
	}, nil
}

func hasRequiredDelegatedScope(scopes, required string) bool {
	for _, scope := range strings.Fields(scopes) {
		if scope == required {
			return true
		}
	}
	return false
}
