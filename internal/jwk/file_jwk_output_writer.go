package jwk

import (
	"fmt"
	"io"
	"os"
)

const (
	privateFilePerm = 0600
	publicFilePerm  = 0644
)

// FileJwkOutputWriter writes each part of a JWK to its own file and reports the
// paths it wrote to a separate stream.
type FileJwkOutputWriter struct {
	log           io.Writer
	outputPath    string
	outputFile    string
	outputBase64  bool
	outputPemKeys bool
}

// NewFileJwkOutputWriter returns a writer that creates files under outputPath
// and reports each one to log. Pass io.Discard to keep it quiet.
func NewFileJwkOutputWriter(log io.Writer, outputPath string, outputFile string, outputBase64 bool, outputPemKeys bool) *FileJwkOutputWriter {
	return &FileJwkOutputWriter{
		log:           log,
		outputPath:    outputPath,
		outputFile:    outputFile,
		outputBase64:  outputBase64,
		outputPemKeys: outputPemKeys,
	}
}

// Write creates the files for key number i. Files holding private key material
// are readable by the owner only.
func (w *FileJwkOutputWriter) Write(o *JWKOutput, i int) error {
	pubName := w.outputFile + "-pub"
	base64Name := w.outputFile + "-base64"

	if err := w.writeFile("JWK Private key", w.outputFile, "jwk", i, o.JWKString, privateFilePerm); err != nil {
		return err
	}
	if err := w.writeFile("JWK Public key", pubName, "jwk", i, o.JWKPublicString, publicFilePerm); err != nil {
		return err
	}
	if w.outputBase64 {
		if err := w.writeFile("Base64 JWK Private key", base64Name, "jwk", i, o.Base64JWK, privateFilePerm); err != nil {
			return err
		}
	}
	if w.outputPemKeys {
		if err := w.writeFile("PEM Public key", w.outputFile, "pub", i, o.PEMPublicKey, publicFilePerm); err != nil {
			return err
		}
		if err := w.writeFile("PEM Private key", w.outputFile, "key", i, o.PEMPrivateKey, privateFilePerm); err != nil {
			return err
		}
	}
	return nil
}

func (w *FileJwkOutputWriter) writeFile(label, name, ext string, i int, content string, perm os.FileMode) error {
	path := getOutputFilePath(w.outputPath, name, ext, i)
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		return fmt.Errorf("writing %s file: %w", label, err)
	}
	if _, err := fmt.Fprintf(w.log, "%s file written to: %s\n", label, path); err != nil {
		return fmt.Errorf("reporting %s file: %w", label, err)
	}
	return nil
}

func getOutputFilePath(outputPath string, outputFile string, ext string, i int) string {
	return fmt.Sprintf("%s/%s-%d.%s", outputPath, outputFile, i, ext)
}
