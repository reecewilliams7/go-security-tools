package jwk

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"errors"
	"testing"

	"github.com/lestrrat-go/jwx/v2/jwk"
)

func newTestOutput(t *testing.T, raw any) *JWKOutput {
	t.Helper()
	key, err := jwk.FromRaw(raw)
	if err != nil {
		t.Fatalf("FromRaw() err = %v", err)
	}
	if err := jwk.AssignKeyID(key); err != nil {
		t.Fatalf("AssignKeyID() err = %v", err)
	}
	o, err := NewJWKOutput(key)
	if err != nil {
		t.Fatalf("NewJWKOutput() err = %v", err)
	}
	return o
}

func TestMarshalJWKS(t *testing.T) {
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey() err = %v", err)
	}
	asymmetric := newTestOutput(t, ec)
	symmetric := newTestOutput(t, []byte("0123456789abcdef0123456789abcdef"))

	tests := []struct {
		name    string
		in      []*JWKOutput
		want    []string // member that identifies each key, in order
		absent  string
		wantErr error
	}{
		{name: "asymmetric keys expose only the public half", in: []*JWKOutput{asymmetric}, want: []string{"x"}, absent: "d"},
		{name: "symmetric keys are rejected", in: []*JWKOutput{symmetric}, wantErr: ErrNoPublicKey},
		{name: "one symmetric key rejects the whole set", in: []*JWKOutput{asymmetric, symmetric}, wantErr: ErrNoPublicKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MarshalJWKS(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("MarshalJWKS() err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if got != nil {
					t.Errorf("MarshalJWKS() = %s, want no output", got)
				}
				return
			}
			var set struct {
				Keys []map[string]string `json:"keys"`
			}
			if err := json.Unmarshal(got, &set); err != nil {
				t.Fatalf("MarshalJWKS() is not valid JSON: %v", err)
			}
			if len(set.Keys) != len(tt.want) {
				t.Fatalf("len(keys) = %d, want %d", len(set.Keys), len(tt.want))
			}
			for i, member := range tt.want {
				if set.Keys[i][member] == "" {
					t.Errorf("key %d has no %q member", i, member)
				}
				if _, ok := set.Keys[i][tt.absent]; ok && tt.absent != "" {
					t.Errorf("key %d has unexpected %q member", i, tt.absent)
				}
			}
		})
	}
}
