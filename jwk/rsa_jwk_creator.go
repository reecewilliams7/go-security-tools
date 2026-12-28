package jwk

import (
	"crypto/rand"
	"crypto/rsa"
	"fmt"

	"github.com/lestrrat-go/jwx/v2/jwk"

	internaljwk "github.com/reecewilliams7/go-security-tools/internal/jwk"
)

// RSAJSONWebKeyCreator creates RSA-based JSON Web Keys.
type RSAJSONWebKeyCreator struct {
	bits int
}

// NewRSAJSONWebKeyCreator creates a new RSAJSONWebKeyCreator with the specified key size in bits.
func NewRSAJSONWebKeyCreator(bits int) *RSAJSONWebKeyCreator {
	c := RSAJSONWebKeyCreator{bits: bits}
	return &c
}

// Create generates a new RSA JSON Web Key.
func (c *RSAJSONWebKeyCreator) Create() (*internaljwk.JWKOutput, error) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, c.bits)
	if err != nil {
		return nil, fmt.Errorf("generating RSA key: %w", err)
	}

	key, err := jwk.FromRaw(rsaKey)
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
