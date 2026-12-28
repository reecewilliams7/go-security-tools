# Tasks

## 1. Shared packages

- [x] 1.1 Write `jwk-generation` from `jwk/` and `internal/jwk/jwk_output.go`. Verify with `go test ./jwk ./internal/jwk`
- [x] 1.2 Write `client-credentials` from `clientcredentials/`. Verify with `go test ./clientcredentials`
- [x] 1.3 Write `pkce` from `pkce/`. Verify with `go test ./pkce`
- [x] 1.4 Write `jwt-decode` from `internal/jwt/`. Verify with `go test ./internal/jwt`

## 2. Front ends

- [x] 2.1 Write `cli` and `jwk-output` from `cmd/gst/` and `internal/jwk/`. Verify with `gst` runs covering files, JWKS, env vars and error exits
- [x] 2.2 Write `tui` from `cmd/gst-tui/tui/`. Verify with a JWK run in tmux
- [x] 2.3 Write `web-ui` from `cmd/gst-web/` and `internal/web/`. Verify with `go test ./internal/web` and a start/stop run

## 3. Delivery

- [x] 3.1 Write `release-pipeline` from `.github/workflows/` and `.goreleaser.yaml`. Verify with `actionlint` and `goreleaser release --snapshot`
- [x] 3.2 Check everything together. Verify with `openspec validate --strict`, `make test` and `make lint`
