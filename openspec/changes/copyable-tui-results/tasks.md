# Tasks

## 1. Results

- [x] 1.1 Return results as sections from every form (`*_form.go`, `result.go`). Verify with `go test ./cmd/gst-tui/tui`
- [x] 1.2 Copy the selected section exactly (`clipboard.go`, `result.go`). Verify with `TestResults_CopyAndPrintAreExact` and by reading the clipboard in tmux
- [x] 1.3 Print the selected section on the normal screen (`result.go`). Verify by capturing the printed JWKS in tmux and parsing it

## 2. Style

- [x] 2.1 Add the shared frame, field components and palette (`styles.go`, `components.go`). Verify with `TestScreensFitTheTerminal` and screenshots
- [x] 2.2 Show a spinner while a form is busy (`model.go`). Verify by generating RSA-4096 keys

## 3. Finish

- [x] 3.1 Update `README.md`. Verify by checking the keys it lists against the app
- [x] 3.2 Run everything. Verify with `make test`, `make lint` and `openspec validate --strict --all`
