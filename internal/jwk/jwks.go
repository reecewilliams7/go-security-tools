package jwk

import (
	"encoding/json"
	"fmt"

	"github.com/lestrrat-go/jwx/v2/jwk"
)

// MarshalJWKS renders the given keys as an indented JSON Web Key Set. Asymmetric
// keys contribute their public half only; symmetric keys have no public half, so
// the full (secret) key is included.
func MarshalJWKS(outputs []*JWKOutput) ([]byte, error) {
	set := jwk.NewSet()
	for i, o := range outputs {
		key := o.JWKPublic
		if key == nil {
			key = o.JWK
		}
		if key == nil {
			return nil, fmt.Errorf("adding key %d to set: no key material", i+1)
		}
		if err := set.AddKey(key); err != nil {
			return nil, fmt.Errorf("adding key %d to set: %w", i+1, err)
		}
	}
	b, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshalling JWKS: %w", err)
	}
	return b, nil
}
