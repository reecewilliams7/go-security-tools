package cmd

import (
	"errors"
	"os"
	"testing"

	internaljwk "github.com/reecewilliams7/go-security-tools/internal/jwk"
)

func TestJWKCreate_JWKSRejectsSymmetricKeys(t *testing.T) {
	for _, keyType := range []string{JwkAlgorithmHs256, JwkAlgorithmHs384, JwkAlgorithmHs512} {
		t.Run(keyType, func(t *testing.T) {
			dir := t.TempDir()
			RootCmd.SetArgs([]string{"jwk", "create", "--kty", keyType, "--output-jwks", "--output-path", dir})
			t.Cleanup(func() { RootCmd.SetArgs(nil) })

			if err := RootCmd.Execute(); !errors.Is(err, internaljwk.ErrNoPublicKey) {
				t.Fatalf("Execute() err = %v, want %v", err, internaljwk.ErrNoPublicKey)
			}
			files, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("ReadDir() err = %v", err)
			}
			if len(files) != 0 {
				t.Errorf("%d files written, want none", len(files))
			}
		})
	}
}
