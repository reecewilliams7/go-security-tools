package jwk

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lestrrat-go/jwx/v2/jwk"
)

// ErrNoPublicKey is returned when a JWKS is requested for a key that has no
// public half. Including the key itself would publish the secret.
var ErrNoPublicKey = errors.New("symmetric keys have no public key to put in a JWKS")

// HasPublicKey reports whether keys of the named type have a public half, and so
// can appear in a JWKS.
func HasPublicKey(keyType string) bool {
	switch keyType {
	case "HS256", "HS384", "HS512":
		return false
	}
	return true
}

// MarshalJWKS renders the public half of each key as an indented JSON Web Key
// Set. It returns ErrNoPublicKey if any key is symmetric.
func MarshalJWKS(outputs []*JWKOutput) ([]byte, error) {
	set := jwk.NewSet()
	for i, o := range outputs {
		if o.JWKPublic == nil {
			return nil, fmt.Errorf("adding key %d to set: %w", i+1, ErrNoPublicKey)
		}
		if err := set.AddKey(o.JWKPublic); err != nil {
			return nil, fmt.Errorf("adding key %d to set: %w", i+1, err)
		}
	}
	b, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshalling JWKS: %w", err)
	}
	return b, nil
}

// WriteJWKSFile writes the keys as a JWKS to <outputFile>.jwks in outputPath and
// reports the path to log.
func WriteJWKSFile(log io.Writer, outputPath, outputFile string, outputs []*JWKOutput) error {
	set, err := MarshalJWKS(outputs)
	if err != nil {
		return err
	}
	path := filepath.Join(outputPath, outputFile+".jwks")
	if err := os.WriteFile(path, set, publicFilePerm); err != nil {
		return fmt.Errorf("writing JWKS file: %w", err)
	}
	if _, err := fmt.Fprintf(log, "JWKS written to: %s\n", path); err != nil {
		return fmt.Errorf("reporting JWKS file: %w", err)
	}
	return nil
}
