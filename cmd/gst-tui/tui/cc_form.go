package tui

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/reecewilliams7/go-security-tools/clientcredentials"
)

type ccField int

const (
	ccFieldCount          ccField = iota // count text input
	ccFieldIDType                        // client-id-type selector
	ccFieldSecretType                    // client-secret-type selector
	ccFieldSecretLength                  // secret length input
	ccFieldSecretEncoding                // secret encoding selector
	ccFieldSubmit                        // generate button
	ccNumFields                          // sentinel
)

var (
	idTypeOptions   = []string{"uuidv7", "short-uuid", "nanoid"}
	secretOptions   = []string{"crypto-rand"}
	encodingOptions = []string{"base64", "base64url", "hex"}
)

type ccFormModel struct {
	focused           ccField
	countInput        textinput.Model
	idTypeIdx         int
	secretTypeIdx     int
	secretLengthInput textinput.Model
	secretEncodingIdx int
	generating        bool
}

func newCCFormModel() ccFormModel {
	count := textinput.New()
	count.Placeholder = "1"
	count.CharLimit = 3
	count.Width = 5
	count.Focus()

	length := textinput.New()
	length.Placeholder = "32"
	length.CharLimit = 2
	length.Width = 5
	length.SetValue("32")

	return ccFormModel{
		focused:           ccFieldCount,
		countInput:        count,
		secretLengthInput: length,
	}
}

func (m ccFormModel) update(msg tea.Msg) (ccFormModel, tea.Cmd) {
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
			if m.focused == ccFieldSubmit {
				m.generating = true
				return m, m.submitCmd()
			}
			m = m.moveFocus(1)
			return m, nil
		// Left and right change selectors here, and move the cursor in text inputs below.
		case "left":
			switch m.focused {
			case ccFieldIDType:
				if m.idTypeIdx > 0 {
					m.idTypeIdx--
				}
			case ccFieldSecretType:
				if m.secretTypeIdx > 0 {
					m.secretTypeIdx--
				}
			case ccFieldSecretEncoding:
				if m.secretEncodingIdx > 0 {
					m.secretEncodingIdx--
				}
			}
		case "right":
			switch m.focused {
			case ccFieldIDType:
				if m.idTypeIdx < len(idTypeOptions)-1 {
					m.idTypeIdx++
				}
			case ccFieldSecretType:
				if m.secretTypeIdx < len(secretOptions)-1 {
					m.secretTypeIdx++
				}
			case ccFieldSecretEncoding:
				if m.secretEncodingIdx < len(encodingOptions)-1 {
					m.secretEncodingIdx++
				}
			}
		}
	}

	// Forward remaining messages to count input when focused.
	var cmd tea.Cmd
	switch m.focused {
	case ccFieldCount:
		m.countInput, cmd = m.countInput.Update(msg)
	case ccFieldSecretLength:
		m.secretLengthInput, cmd = m.secretLengthInput.Update(msg)
	}
	return m, cmd
}

func (m ccFormModel) moveFocus(delta int) ccFormModel {
	next := int(m.focused) + delta
	if next < 0 {
		next = int(ccNumFields) - 1
	} else if next >= int(ccNumFields) {
		next = 0
	}
	m.focused = ccField(next)

	m.countInput.Blur()
	m.secretLengthInput.Blur()
	switch m.focused {
	case ccFieldCount:
		m.countInput.Focus()
	case ccFieldSecretLength:
		m.secretLengthInput.Focus()
	}
	return m
}

func (m ccFormModel) submitCmd() tea.Cmd {
	idType := idTypeOptions[m.idTypeIdx]
	secretType := secretOptions[m.secretTypeIdx]
	secretEncoding := encodingOptions[m.secretEncodingIdx]
	countStr := m.countInput.Value()
	if countStr == "" {
		countStr = "1"
	}
	count, err := strconv.Atoi(countStr)
	if err != nil || count < 1 {
		count = 1
	}
	if count > 100 {
		count = 100
	}
	secretLenStr := m.secretLengthInput.Value()
	if secretLenStr == "" {
		secretLenStr = "32"
	}
	secretLen, err := strconv.Atoi(secretLenStr)
	if err != nil || secretLen < 16 {
		secretLen = 16
	}
	if secretLen > 64 {
		secretLen = 64
	}

	return func() tea.Msg {
		var idCreator clientcredentials.ClientIDCreator
		switch idType {
		case "uuidv7":
			idCreator = clientcredentials.NewUUIDv7ClientIDCreator()
		case "short-uuid":
			idCreator = clientcredentials.NewShortUUIDClientIDCreator()
		case "nanoid":
			idCreator = clientcredentials.NewNanoidClientIDCreator()
		default:
			return showError("Choosing client ID type", fmt.Errorf("unknown type %q", idType))
		}

		var secretCreator clientcredentials.ClientSecretCreator
		switch secretType {
		case "crypto-rand":
			secretCreator = clientcredentials.NewCryptoRandClientSecretCreatorWithConfig(secretLen, secretEncoding)
		default:
			return showError("Choosing client secret type", fmt.Errorf("unknown type %q", secretType))
		}

		ccc := clientcredentials.NewClientCredentialsCreator(idCreator, secretCreator)

		r := result{title: "Client credentials"}
		for i := 1; i <= count; i++ {
			cc, err := ccc.CreateClientCredentials()
			if err != nil {
				return showError("Creating credentials", err)
			}
			r.sections = append(r.sections,
				section{title: fmt.Sprintf("Credentials %d · Client ID", i), body: cc.ClientID()},
				section{title: fmt.Sprintf("Credentials %d · Client secret", i), body: cc.ClientSecret()},
			)
		}
		return showResult(r)
	}
}

func (m ccFormModel) page(width int) page {
	body := renderInput(m.focused == ccFieldCount, "Count", m.countInput, width) +
		renderSelector(m.focused == ccFieldIDType, "Client ID type", idTypeOptions, m.idTypeIdx) +
		renderSelector(m.focused == ccFieldSecretType, "Client secret type", secretOptions, m.secretTypeIdx) +
		renderInput(m.focused == ccFieldSecretLength, "Secret length", m.secretLengthInput, width) +
		renderSelector(m.focused == ccFieldSecretEncoding, "Secret encoding", encodingOptions, m.secretEncodingIdx) +
		renderButton(m.focused == ccFieldSubmit, "Generate")
	return page{title: "Create client credentials", body: body, help: []key{{"tab/↑/↓", "move"}, {"←/→", "change"}, {"enter", "confirm"}, {"esc", "back"}}}
}
