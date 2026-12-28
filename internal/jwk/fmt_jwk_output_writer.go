package jwk

import (
	"bytes"
	"fmt"
	"io"
)

const (
	asteriskLine = "**********************************************************"
	dashLine     = "---------------------------"
	emptyLine    = ""
)

// FmtJWKOutputWriter writes human-readable JWK output to a stream.
type FmtJWKOutputWriter struct {
	out           io.Writer
	outputBase64  bool
	outputPemKeys bool
}

// NewFmtJWKOutputWriter returns a writer that prints keys to out.
func NewFmtJWKOutputWriter(out io.Writer, outputBase64 bool, outputPemKeys bool) *FmtJWKOutputWriter {
	return &FmtJWKOutputWriter{
		out:           out,
		outputBase64:  outputBase64,
		outputPemKeys: outputPemKeys,
	}
}

// Write prints key number i. Each JSON value stays on one unbroken line.
func (w *FmtJWKOutputWriter) Write(o *JWKOutput, i int) error {
	var b bytes.Buffer
	fmt.Fprintln(&b, asteriskLine)
	fmt.Fprintf(&b, "Writing JWK %d\n", i)
	fmt.Fprintln(&b, asteriskLine)
	fmt.Fprintln(&b, "JWK Private Key:")
	fmt.Fprintln(&b, o.JWKString)
	fmt.Fprintln(&b, emptyLine)
	fmt.Fprintln(&b, dashLine)
	fmt.Fprintln(&b, emptyLine)
	fmt.Fprintln(&b, "JWK Public Key:")
	fmt.Fprintln(&b, o.JWKPublicString)

	if w.outputBase64 {
		fmt.Fprintln(&b, emptyLine)
		fmt.Fprintln(&b, dashLine)
		fmt.Fprintln(&b, emptyLine)
		fmt.Fprintln(&b, "Base64 Encoded JWK Private Key:")
		fmt.Fprintln(&b, o.Base64JWK)
		fmt.Fprintln(&b, emptyLine)
	}
	if w.outputPemKeys {
		fmt.Fprintln(&b, dashLine)
		fmt.Fprintln(&b, emptyLine)
		fmt.Fprintf(&b, "PEM Encoded %s Private Key:\n", o.JWK.KeyType())
		fmt.Fprintln(&b, o.PEMPrivateKey)
		fmt.Fprintln(&b, emptyLine)
		fmt.Fprintln(&b, dashLine)
		fmt.Fprintln(&b, emptyLine)
		fmt.Fprintf(&b, "PEM Encoded %s Public Key:\n", o.JWK.KeyType())
		fmt.Fprintln(&b, o.PEMPublicKey)
		fmt.Fprintln(&b, emptyLine)
	}
	fmt.Fprintln(&b, asteriskLine)

	if _, err := w.out.Write(b.Bytes()); err != nil {
		return fmt.Errorf("printing JWK: %w", err)
	}
	return nil
}
