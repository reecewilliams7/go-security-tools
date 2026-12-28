package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	internaljwk "github.com/reecewilliams7/go-security-tools/internal/jwk"
	"github.com/reecewilliams7/go-security-tools/jwk"
)

type jwkField int

const (
	jwkFieldKeyType    jwkField = iota // key-type selector
	jwkFieldCount                      // count text input
	jwkFieldBase64                     // base64 toggle
	jwkFieldPEMKeys                    // PEM keys toggle
	jwkFieldJWKS                       // JWKS output toggle
	jwkFieldOutputPath                 // output-path text input
	jwkFieldOutputFile                 // output-file text input
	jwkFieldSubmit                     // generate button
	jwkNumFields                       // sentinel
)

var keyTypeOptions = []string{
	"RSA-2048",
	"RSA-4096",
	"ECDSA-P256",
	"ECDSA-P384",
	"ECDSA-P521",
	"OKP-Ed25519",
	"OKP-X25519",
	"HS256",
	"HS384",
	"HS512",
}

type jwkFormModel struct {
	focused    jwkField
	keyTypeIdx int
	countInput textinput.Model
	base64     bool
	pemKeys    bool
	jwks       bool
	outputPath textinput.Model
	outputFile textinput.Model
	generating bool
}

func newJWKFormModel() jwkFormModel {
	count := textinput.New()
	count.Placeholder = "1"
	count.CharLimit = 2
	count.Width = 5

	path := textinput.New()
	path.Placeholder = "(leave empty to show the keys here)"
	path.CharLimit = 256
	path.Width = 45

	file := textinput.New()
	file.Placeholder = "create-jwk"
	file.CharLimit = 64
	file.Width = 30
	file.SetValue("create-jwk")

	m := jwkFormModel{
		focused:    jwkFieldKeyType,
		countInput: count,
		outputPath: path,
		outputFile: file,
	}
	return m
}

func (m jwkFormModel) update(msg tea.Msg) (jwkFormModel, tea.Cmd) {
	if m.generating {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			return m, navigate(screenMenu)
		case "tab", "down":
			m = m.moveFocus(1)
			return m, nil
		case "shift+tab", "up":
			m = m.moveFocus(-1)
			return m, nil
		case "enter":
			if m.focused == jwkFieldSubmit {
				m.generating = true
				return m, m.submitCmd()
			}
			m = m.moveFocus(1)
			return m, nil
		// Left and right change selectors here, and move the cursor in text inputs below.
		case "left":
			if m.focused == jwkFieldKeyType && m.keyTypeIdx > 0 {
				m.keyTypeIdx--
			}
		case "right":
			if m.focused == jwkFieldKeyType && m.keyTypeIdx < len(keyTypeOptions)-1 {
				m.keyTypeIdx++
			}
		case " ":
			switch m.focused {
			case jwkFieldBase64:
				m.base64 = !m.base64
			case jwkFieldPEMKeys:
				m.pemKeys = !m.pemKeys
			case jwkFieldJWKS:
				if internaljwk.HasPublicKey(keyTypeOptions[m.keyTypeIdx]) {
					m.jwks = !m.jwks
				}
			}
			// Paths and file names may contain spaces, so let those inputs have it.
			if m.focused != jwkFieldOutputPath && m.focused != jwkFieldOutputFile {
				return m, nil
			}
		}
	}

	// Forward remaining messages to the active text input.
	var cmd tea.Cmd
	switch m.focused {
	case jwkFieldCount:
		m.countInput, cmd = m.countInput.Update(msg)
	case jwkFieldOutputPath:
		m.outputPath, cmd = m.outputPath.Update(msg)
	case jwkFieldOutputFile:
		m.outputFile, cmd = m.outputFile.Update(msg)
	}
	return m, cmd
}

func (m jwkFormModel) moveFocus(delta int) jwkFormModel {
	next := int(m.focused) + delta
	if next < 0 {
		next = int(jwkNumFields) - 1
	} else if next >= int(jwkNumFields) {
		next = 0
	}
	m.focused = jwkField(next)

	// Sync text-input focus state.
	m.countInput.Blur()
	m.outputPath.Blur()
	m.outputFile.Blur()
	switch m.focused {
	case jwkFieldCount:
		m.countInput.Focus()
	case jwkFieldOutputPath:
		m.outputPath.Focus()
	case jwkFieldOutputFile:
		m.outputFile.Focus()
	}
	return m
}

func (m jwkFormModel) submitCmd() tea.Cmd {
	// Capture values now; the closure runs in a goroutine.
	keyType := keyTypeOptions[m.keyTypeIdx]
	base64 := m.base64
	pemKeys := m.pemKeys
	jwks := m.jwks && internaljwk.HasPublicKey(keyType)
	outputPath := strings.TrimSpace(m.outputPath.Value())
	outputFile := strings.TrimSpace(m.outputFile.Value())
	if outputFile == "" {
		outputFile = "create-jwk"
	}
	countStr := m.countInput.Value()
	if countStr == "" {
		countStr = "1"
	}
	count, err := strconv.Atoi(countStr)
	if err != nil || count < 1 {
		count = 1
	}
	if count > 10 {
		count = 10
	}

	return func() tea.Msg {
		var creator jwk.JWKCreator
		switch keyType {
		case "RSA-2048":
			creator = jwk.NewRSAJSONWebKeyCreator(2048)
		case "RSA-4096":
			creator = jwk.NewRSAJSONWebKeyCreator(4096)
		case "ECDSA-P256":
			creator = jwk.NewECDSAJWKCreator("P256")
		case "ECDSA-P384":
			creator = jwk.NewECDSAJWKCreator("P384")
		case "ECDSA-P521":
			creator = jwk.NewECDSAJWKCreator("P521")
		case "OKP-Ed25519":
			creator = jwk.NewOKPJWKCreator("Ed25519")
		case "OKP-X25519":
			creator = jwk.NewOKPJWKCreator("X25519")
		case "HS256":
			creator = jwk.NewHMACJWKCreator("HS256")
		case "HS384":
			creator = jwk.NewHMACJWKCreator("HS384")
		case "HS512":
			creator = jwk.NewHMACJWKCreator("HS512")
		default:
			creator = jwk.NewRSAJSONWebKeyCreator(2048)
		}

		if outputPath != "" {
			return writeJWKFiles(creator, count, outputPath, outputFile, base64, pemKeys, jwks)
		}
		return showJWKs(creator, keyType, count, base64, pemKeys, jwks)
	}
}

// writeJWKFiles writes the keys to disk and lists the files that were created.
func writeJWKFiles(creator jwk.JWKCreator, count int, outputPath, outputFile string, base64, pemKeys, jwks bool) tea.Msg {
	r := result{title: "Keys written to " + outputPath}
	var outputs []*internaljwk.JWKOutput
	for i := 1; i <= count; i++ {
		o, err := creator.Create()
		if err != nil {
			return showError("Creating JWK", err)
		}
		outputs = append(outputs, o)
		var written strings.Builder
		w := internaljwk.NewFileJwkOutputWriter(&written, outputPath, outputFile, base64, pemKeys)
		if err := w.Write(o, i); err != nil {
			return showError("Writing JWK to file", err)
		}
		r.sections = append(r.sections, section{title: fmt.Sprintf("JWK %d · Files", i), body: written.String()})
	}
	if jwks {
		var written strings.Builder
		if err := internaljwk.WriteJWKSFile(&written, outputPath, outputFile, outputs); err != nil {
			return showError("Writing JWKS to file", err)
		}
		r.sections = append(r.sections, section{title: "JWKS · File", body: written.String()})
	}
	return showResult(r)
}

// showJWKs presents each representation of each key as its own section, so any
// of them can be copied without the text around it.
func showJWKs(creator jwk.JWKCreator, keyType string, count int, base64, pemKeys, jwks bool) tea.Msg {
	r := result{title: keyType + " keys"}
	var outputs []*internaljwk.JWKOutput
	for i := 1; i <= count; i++ {
		o, err := creator.Create()
		if err != nil {
			return showError("Creating JWK", err)
		}
		outputs = append(outputs, o)

		add := func(name, body string) {
			if body != "" {
				r.sections = append(r.sections, section{title: fmt.Sprintf("JWK %d · %s", i, name), body: body})
			}
		}
		add("Private key", o.JWKString)
		add("Public key", o.JWKPublicString)
		if base64 {
			add("Base64 private key", o.Base64JWK)
		}
		if pemKeys {
			add("PEM private key", o.PEMPrivateKey)
			add("PEM public key", o.PEMPublicKey)
		}
	}
	if jwks {
		set, err := internaljwk.MarshalJWKS(outputs)
		if err != nil {
			return showError("Building JWKS", err)
		}
		r.sections = append(r.sections, section{title: "JWKS · Public keys", body: string(set)})
	}
	return showResult(r)
}

func (m jwkFormModel) page(width int) page {
	jwksField := renderToggle(m.focused == jwkFieldJWKS, "Output JWKS", m.jwks)
	if keyType := keyTypeOptions[m.keyTypeIdx]; !internaljwk.HasPublicKey(keyType) {
		jwksField = renderField(m.focused == jwkFieldJWKS, "Output JWKS", mutedStyle.Render("not available: "+keyType+" has no public key"))
	}
	body := renderSelector(m.focused == jwkFieldKeyType, "Key type", keyTypeOptions, m.keyTypeIdx) +
		renderInput(m.focused == jwkFieldCount, "Count", m.countInput, width) +
		renderToggle(m.focused == jwkFieldBase64, "Output Base64", m.base64) +
		renderToggle(m.focused == jwkFieldPEMKeys, "Output PEM keys", m.pemKeys) +
		jwksField +
		renderInput(m.focused == jwkFieldOutputPath, "Output path", m.outputPath, width) +
		renderInput(m.focused == jwkFieldOutputFile, "Output file", m.outputFile, width) +
		renderButton(m.focused == jwkFieldSubmit, "Generate")
	return page{title: "Create JWK", body: body, help: []key{{"tab/↑/↓", "move"}, {"←/→", "change"}, {"space", "toggle"}, {"enter", "confirm"}, {"esc", "back"}}}
}
