# Contributing

Thank you for wanting to help.

- Keep to the standard library; keelson has no dependencies and should stay that
  way.
- Run `gofmt`, `make lint` and `make test` before sending a change. The readers have
  fuzz tests: `go test ./internal/yaml -fuzz=Fuzz -fuzztime=1m`.
- A new finding needs an entry in `internal/check/rules.go` and a line in the test
  `TestCodes`, whose files raise this finding and nothing else.
- No message may hold a value that could be a secret. Use `Show` of the schema.
- Names, addresses and secrets in code, tests and documents are made up or come
  from the documentation ranges, such as `.example` and 192.0.2.0/24.

Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
