package jwk

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"

	"github.com/lestrrat-go/jwx/v2/jwk"

	internaljwk "github.com/reecewilliams7/go-security-tools/internal/jwk"
)

// ECDSAJWKCreator creates ECDSA-based JSON Web Keys.
type ECDSAJWKCreator struct {
	curveType string
}

// NewECDSAJWKCreator creates a new ECDSAJWKCreator with the specified curve type.
// Supported curve types are "P256", "P384", and "P521".
func NewECDSAJWKCreator(curveType string) *ECDSAJWKCreator {
	c := ECDSAJWKCreator{curveType: curveType}
	return &c
}

// Create generates a new ECDSA JSON Web Key.
func (c *ECDSAJWKCreator) Create() (*internaljwk.JWKOutput, error) {
	var curve elliptic.Curve
	switch c.curveType {
	case "P256":
		curve = elliptic.P256()
	case "P384":
		curve = elliptic.P384()
	case "P521":
		curve = elliptic.P521()
	default:
		curve = elliptic.P256()
	}

	ecdsaKey, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating ECDSA key: %w", err)
	}

	key, err := jwk.FromRaw(ecdsaKey)
	if err != nil {
		return nil, fmt.Errorf("building JWK: %w", err)
	}

	if err := jwk.AssignKeyID(key); err != nil {
		return nil, fmt.Errorf("assigning key ID: %w", err)
	}

	jo, err := internaljwk.NewJWKOutput(key)
	if err != nil {
		return nil, fmt.Errorf("formatting JWK: %w", err)
	}

	return jo, nil
}
