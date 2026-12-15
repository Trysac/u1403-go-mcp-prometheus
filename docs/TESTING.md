# Testing

## Running

```sh
go test -cover .          # tests with coverage summary
go run ./scripts/check    # every gate, as CI and the factory run it
```

Note: this revision contains no `_test.go` files and no `scripts/check` program in the supplied code, so these commands currently report no tests.

## Policy

- Statement coverage of the library must stay at or above 80 %; the gate is intended to fail below it.
- Tests are intended to live in package `gomcpprometheus_test` and exercise the public API only, asserting return values, returned errors (`errors.Is`) and their messages.
- Table-driven tests with `t.Run` subtests are preferred; usage is to be documented with runnable `Example` functions verified through `// Output:` comments.
- Tests must be deterministic: no network, no wall clock, no dependence on test order. Tests use a mock Prometheus HTTP API by default; a real Prometheus is used only when PROMETHEUS_URL is set, and otherwise the test skips with a warning.
- Each bug fix is intended to start with a failing test that reproduces it.

## Existing tests

None in this revision. The specified acceptance tests (range, step and series limits; template injection; audit line content) are not yet written.

## Layout

`<file>_test.go` sits next to the file it tests. Fixtures and golden files go in `testdata/`.
