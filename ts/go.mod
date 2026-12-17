// ts/ is TypeScript, not Go. This file makes it a module of its own so the Go
// toolchain's ./... (go vet, go test, golangci-lint) never walks into it:
// npm packages under ts/*/node_modules ship .go files of their own.
module github.com/franwerner/open-record/ts

go 1.26
