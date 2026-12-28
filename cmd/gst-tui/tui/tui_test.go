package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// newTestModel returns a model of the given size whose copies land in *copied.
func newTestModel(t *testing.T, width, height int) (Model, *string) {
	t.Helper()
	copied := new(string)
	m := NewModel("1.2.3")
	m.copy = func(s string) bool { *copied = s; return true }
	return send(t, m, tea.WindowSizeMsg{Width: width, Height: height}), copied
}

// send delivers msg and any of the TUI's own messages that result from it. Other
// commands, such as the spinner and cursor blink, reschedule themselves forever.
func send(t *testing.T, m Model, msg tea.Msg) Model {
	t.Helper()
	next, cmd := m.Update(msg)
	m = next.(Model)
	if cmd == nil {
		return m
	}
	msgs := []tea.Msg{cmd()}
	if batch, ok := msgs[0].(tea.BatchMsg); ok {
		msgs = nil
		for _, c := range batch {
			msgs = append(msgs, c())
		}
	}
	for _, out := range msgs {
		switch out.(type) {
		case navigateMsg, copiedMsg, printedMsg:
			m = send(t, m, out)
		}
	}
	return m
}

var keyTypes = map[string]tea.KeyType{
	"enter": tea.KeyEnter, "tab": tea.KeyTab, "shift+tab": tea.KeyShiftTab, "esc": tea.KeyEsc,
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "space": tea.KeySpace,
}

func press(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	for _, k := range keys {
		if typ, ok := keyTypes[k]; ok {
			msg := tea.KeyMsg{Type: typ}
			if k == "space" {
				msg.Runes = []rune(" ")
			}
			m = send(t, m, msg)
			continue
		}
		m = send(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	}
	return m
}

// generateJWKs opens the JWK form, turns on every output and submits.
func generateJWKs(t *testing.T, m Model, count string) Model {
	t.Helper()
	m = press(t, m, "enter", "tab", count, "tab", "space", "tab", "space", "tab", "space", "tab", "tab", "tab", "enter")
	if m.screen != screenResult {
		t.Fatalf("screen = %v, want the results screen", m.screen)
	}
	return m
}

// Regression test: values wider than the terminal used to gain line breaks,
// which left the copied JWK unparsable.
func TestResults_CopyAndPrintAreExact(t *testing.T) {
	for _, width := range []int{20, 40, 80, 120, 500} {
		t.Run(fmt.Sprintf("width %d", width), func(t *testing.T) {
			t.Parallel()
			m, copied := newTestModel(t, width, 24)
			m = generateJWKs(t, m, "1")

			wantTitles := []string{
				"JWK 1 · Private key", "JWK 1 · Public key", "JWK 1 · Base64 private key",
				"JWK 1 · PEM private key", "JWK 1 · PEM public key", "JWKS · Public keys",
			}
			if len(m.result.result.sections) != len(wantTitles) {
				t.Fatalf("len(sections) = %d, want %d", len(m.result.result.sections), len(wantTitles))
			}
			for i, title := range wantTitles {
				s := m.result.result.sections[i]
				if s.title != title {
					t.Errorf("section %d title = %q, want %q", i, s.title, title)
				}
				m = press(t, m, "c")
				if *copied != s.body {
					t.Errorf("%s: copied text differs from the generated text", title)
				}
				if strings.HasPrefix(s.body, "{") && !json.Valid([]byte(*copied)) {
					t.Errorf("%s: copied text is not valid JSON", title)
				}

				var out bytes.Buffer
				p := &printCommand{section: s}
				p.SetStdin(strings.NewReader("\n"))
				p.SetStdout(&out)
				if err := p.Run(); err != nil {
					t.Fatalf("%s: Run() err = %v", title, err)
				}
				if !strings.Contains(out.String(), strings.TrimRight(s.body, "\n")) {
					t.Errorf("%s: printed text differs from the generated text", title)
				}
				m = press(t, m, "tab")
			}
			if m.result.selected != 0 {
				t.Errorf("selected = %d after a full cycle, want 0", m.result.selected)
			}
		})
	}
}

func TestResults_ResizeKeepsText(t *testing.T) {
	m, copied := newTestModel(t, 200, 40)
	m = generateJWKs(t, m, "1")
	m = press(t, m, "c")
	before := *copied
	m = send(t, m, tea.WindowSizeMsg{Width: 30, Height: 10})
	press(t, m, "c")
	if *copied != before {
		t.Error("copied text changed after a resize")
	}
}

func TestDrawBody(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		width int
		want  []string
	}{
		{name: "fits", body: "abc", width: 10, want: []string{"│ abc"}},
		{name: "wrapped lines are marked", body: "abcdef\ng", width: 5, want: []string{"│ abc", "┆ def", "│ g"}},
		{name: "never splits a character", body: "ééé", width: 4, want: []string{"│ éé", "┆ é"}},
		{name: "keeps indentation", body: "  a", width: 10, want: []string{"│   a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := drawBody(tt.body, tt.width, lipgloss.NewStyle())
			for i := range got {
				got[i] = ansi.Strip(got[i])
			}
			if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
				t.Errorf("drawBody(%q, %d) = %q, want %q", tt.body, tt.width, got, tt.want)
			}
		})
	}
}

func TestScreensFitTheTerminal(t *testing.T) {
	sizes := []struct{ width, height int }{{80, 24}, {50, 24}, {200, 60}}
	screens := map[string]func(*testing.T, Model) Model{
		"menu":        func(_ *testing.T, m Model) Model { return m },
		"jwk":         func(t *testing.T, m Model) Model { return press(t, m, "enter") },
		"credentials": func(t *testing.T, m Model) Model { return press(t, m, "down", "enter") },
		"pkce":        func(t *testing.T, m Model) Model { return press(t, m, "down", "down", "enter") },
		"jwt":         func(t *testing.T, m Model) Model { return press(t, m, "down", "down", "down", "enter") },
		"results":     func(t *testing.T, m Model) Model { return press(t, generateJWKs(t, m, "2"), "tab", "c") },
		"error":       func(t *testing.T, m Model) Model { return press(t, m, "down", "down", "down", "enter", "tab", "enter") },
	}
	for name, open := range screens {
		for _, size := range sizes {
			t.Run(fmt.Sprintf("%s %dx%d", name, size.width, size.height), func(t *testing.T) {
				t.Parallel()
				m, _ := newTestModel(t, size.width, size.height)
				view := open(t, m).View()
				if !utf8.ValidString(view) {
					t.Error("view is not valid UTF-8")
				}
				if got := lipgloss.Width(view); got > size.width {
					t.Errorf("view width = %d, want at most %d", got, size.width)
				}
				if got := lipgloss.Height(view); got > size.height {
					t.Errorf("view height = %d, want at most %d", got, size.height)
				}
			})
		}
	}
}

func TestCountsAreClamped(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want int // sections
	}{
		{name: "jwk above maximum", keys: []string{"enter", "left", "right", "right", "tab", "99", "tab", "tab", "tab", "tab", "tab", "tab", "enter"}, want: 20},
		{name: "credentials default", keys: []string{"down", "enter", "shift+tab", "enter"}, want: 2},
		{name: "pkce above maximum", keys: []string{"down", "down", "enter", "50", "tab", "enter"}, want: 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m, _ := newTestModel(t, 80, 24)
			m = press(t, m, tt.keys...)
			if got := len(m.result.result.sections); got != tt.want {
				t.Errorf("len(sections) = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestJWKFilesAreListed(t *testing.T) {
	dir := t.TempDir()
	m, _ := newTestModel(t, 80, 24)
	m = press(t, m, "enter", "tab", "tab", "tab", "tab", "tab", dir, "tab", "tab", "enter")

	path := filepath.Join(dir, "create-jwk-1.jwk")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("private key file: %v", err)
	}
	if body := m.result.result.sections[0].body; !strings.Contains(body, path) {
		t.Errorf("results = %q, want them to list %s", body, path)
	}
}

func TestJWTStatus(t *testing.T) {
	tests := []struct {
		name, token, want string
		warn              bool
	}{
		{name: "expired", token: "eyJhbGciOiJub25lIn0.eyJleHAiOjF9.x", want: "Expired at 1970-01-01", warn: true},
		{name: "no expiry", token: "eyJhbGciOiJub25lIn0.e30.x", want: "No expiry claim"},
		{name: "valid", token: "eyJhbGciOiJub25lIn0.eyJleHAiOjk5OTk5OTk5OTl9.x", want: "Not expired"},
		{name: "malformed", token: "nope", want: "expected 3 dot-separated parts", warn: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m, _ := newTestModel(t, 80, 24)
			m = press(t, m, "down", "down", "down", "enter", tt.token, "tab", "enter")
			got := m.result.result
			if !strings.Contains(got.status, tt.want) || got.warn != tt.warn {
				t.Errorf("status = %q (warn %v), want %q (warn %v)", got.status, got.warn, tt.want, tt.warn)
			}
		})
	}
}

func TestJWKSFile(t *testing.T) {
	// right moves from RSA-2048 to the given key type.
	tests := []struct {
		name     string
		right    int
		wantFile bool
	}{
		{name: "ECDSA-P256", right: 2, wantFile: true},
		{name: "HS256", right: 7, wantFile: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			m, _ := newTestModel(t, 80, 24)
			// Turn JWKS on while RSA is selected, then go back and change the type.
			m = press(t, m, "enter", "tab", "tab", "tab", "tab", "space", "up", "up", "up", "up")
			for range tt.right {
				m = press(t, m, "right")
			}
			if got := strings.Contains(m.View(), "not available"); got == tt.wantFile {
				t.Errorf("JWKS shown as unavailable = %v, want %v", got, !tt.wantFile)
			}
			m = press(t, m, "tab", "tab", "tab", "tab", "tab", dir, "tab", "tab", "enter")

			sections := m.result.result.sections
			if got := sections[len(sections)-1].title == "JWKS · File"; got != tt.wantFile {
				t.Errorf("results list the JWKS file = %v, want %v", got, tt.wantFile)
			}
			_, err := os.Stat(filepath.Join(dir, "create-jwk.jwks"))
			if got := err == nil; got != tt.wantFile {
				t.Errorf("JWKS file exists = %v, want %v", got, tt.wantFile)
			}
			if _, err := os.Stat(filepath.Join(dir, "create-jwk-1.jwk")); err != nil {
				t.Errorf("private key file: %v", err)
			}
		})
	}
}

func TestSpacesInJWKForm(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my keys")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("Mkdir() err = %v", err)
	}
	m, _ := newTestModel(t, 80, 24)
	// A space in Count is ignored, so "2" stays a valid number.
	m = press(t, m, "enter", "tab", "2", "space", "tab", "tab", "tab", "tab")
	press(t, m, strings.TrimSuffix(dir, " keys"), "space", "keys", "tab", "space", "v2", "tab", "enter")

	for _, name := range []string{"create-jwk v2-1.jwk", "create-jwk v2-2.jwk"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("private key file: %v", err)
		}
	}
}

func TestArrowKeysMoveTheCursorInInputs(t *testing.T) {
	m, _ := newTestModel(t, 80, 24)

	jwkForm := press(t, m, "enter", "tab", "tab", "tab", "tab", "tab", "ac", "left", "b", "right", "d")
	if got := jwkForm.jwk.outputPath.Value(); got != "abcd" {
		t.Errorf("output path = %q, want %q", got, "abcd")
	}
	if jwkForm.jwk.keyTypeIdx != 0 {
		t.Errorf("keyTypeIdx = %d after arrows in an input, want 0", jwkForm.jwk.keyTypeIdx)
	}

	ccForm := press(t, m, "down", "enter", "13", "left", "2")
	if got := ccForm.cc.countInput.Value(); got != "123" {
		t.Errorf("count = %q, want %q", got, "123")
	}
	ccForm = press(t, ccForm, "tab", "right")
	if ccForm.cc.idTypeIdx != 1 {
		t.Errorf("idTypeIdx = %d after right on the selector, want 1", ccForm.cc.idTypeIdx)
	}
}
