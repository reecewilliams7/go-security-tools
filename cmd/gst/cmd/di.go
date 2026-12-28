package cmd

import (
	"fmt"
	"os"

	"github.com/reecewilliams7/go-security-tools/clientcredentials"
	internaljwk "github.com/reecewilliams7/go-security-tools/internal/jwk"
	"github.com/reecewilliams7/go-security-tools/jwk"
)

func buildClientCredentialsCreator(clientIDType string, clientSecretType string, secretLength int, secretEncoding string) (*clientcredentials.ClientCredentialsCreator, error) {
	var clientIDCreator clientcredentials.ClientIDCreator
	var clientSecretCreator clientcredentials.ClientSecretCreator

	switch clientIDType {
	case ClientIdTypeUUIDv7:
		clientIDCreator = clientcredentials.NewUUIDv7ClientIDCreator()
	case ClientIdTypeShort:
		clientIDCreator = clientcredentials.NewShortUUIDClientIDCreator()
	case ClientIdTypeNanoid:
		clientIDCreator = clientcredentials.NewNanoidClientIDCreator()
	default:
		return &clientcredentials.ClientCredentialsCreator{}, fmt.Errorf("unknown client id type: %s", clientIDType)
	}

	switch clientSecretType {
	case ClientSecretTypeCryptoRand:
		clientSecretCreator = clientcredentials.NewCryptoRandClientSecretCreatorWithConfig(secretLength, secretEncoding)
	default:
		return &clientcredentials.ClientCredentialsCreator{}, fmt.Errorf("unknown client secret type: %s", clientSecretType)
	}

	ccc := clientcredentials.NewClientCredentialsCreator(clientIDCreator, clientSecretCreator)

	return ccc, nil
}

func buildJWKCreator(jwkAlgorithm string) (jwk.JWKCreator, error) {
	switch jwkAlgorithm {
	case JwkAlgorithmRsa2048:
		return jwk.NewRSAJSONWebKeyCreator(2048), nil
	case JwkAlgorithmRsa4096:
		return jwk.NewRSAJSONWebKeyCreator(4096), nil
	case JwkAlgorithmEcdsaP256:
		return jwk.NewECDSAJWKCreator("P256"), nil
	case JwkAlgorithmEcdsaP384:
		return jwk.NewECDSAJWKCreator("P384"), nil
	case JwkAlgorithmEcdsaP521:
		return jwk.NewECDSAJWKCreator("P521"), nil
	case JwkAlgorithmOkpEd25519:
		return jwk.NewOKPJWKCreator("Ed25519"), nil
	case JwkAlgorithmOkpX25519:
		return jwk.NewOKPJWKCreator("X25519"), nil
	case JwkAlgorithmHs256:
		return jwk.NewHMACJWKCreator("HS256"), nil
	case JwkAlgorithmHs384:
		return jwk.NewHMACJWKCreator("HS384"), nil
	case JwkAlgorithmHs512:
		return jwk.NewHMACJWKCreator("HS512"), nil
	default:
		return nil, fmt.Errorf("unknown JWK algorithm: %s", jwkAlgorithm)
	}
}

func buildJWKWriter(outputPath string, outputFile string, outputBase64 bool, outputPemKeys bool) (internaljwk.JWKOutputWriter, error) {
	writeToFile := false

	if len(outputPath) > 0 {
		if _, err := os.Stat(outputPath); err != nil {
			return nil, fmt.Errorf("checking output path: %w", err)
		}
		fmt.Printf("Output path specified so will write JWK files to following location: %s\n", outputPath)
		writeToFile = true
	}

	if writeToFile {
		return internaljwk.NewFileJwkOutputWriter(os.Stdout, outputPath, outputFile, outputBase64, outputPemKeys), nil
	}
	return internaljwk.NewFmtJWKOutputWriter(os.Stdout, outputBase64, outputPemKeys), nil
}
