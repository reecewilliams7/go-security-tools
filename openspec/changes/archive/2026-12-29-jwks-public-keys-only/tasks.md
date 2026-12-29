# Tasks

## 1. Shared package

- [x] 1.1 Reject keys without a public half in `MarshalJWKS`, and add `HasPublicKey` and `WriteJWKSFile` (`internal/jwk/jwks.go`). Verify with `go test ./internal/jwk`

## 2. Apps

- [x] 2.1 Reject symmetric types early in `cmd/gst/cmd/jwk_create.go` and update the flag help. Verify with `go test ./cmd/gst/cmd` and by checking that a failed run writes no files
- [x] 2.2 Disable the option and write the JWKS file in `cmd/gst-tui/tui/jwk_form.go`. Verify with `go test ./cmd/gst-tui/tui`
- [x] 2.3 Reject symmetric types in `internal/web/handlers.go`. Verify with `go test ./internal/web`

## 3. Finish

- [x] 3.1 Update `README.md` and `docs/gst_jwk_create.md`. Verify with `make docs`
- [x] 3.2 Run everything. Verify with `make test`, `make lint` and `openspec validate --strict --all`
