# shortener

A URL shortener backend in Go. SPEC.md is the contract: follow it exactly.

## Commands

- Test: `go test -race ./...`
- Vet: `go vet ./...`

## Rules

- Standard library only. Do not add a dependency.
- Go 1.22+ routing patterns on `http.ServeMux`. No framework.
- Errors go to the client as JSON; internal error text never does.
- Every endpoint has a handler test with `httptest`.
- Run the tests and vet before you say that you are done.
