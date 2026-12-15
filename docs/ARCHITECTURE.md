# Architecture

## Purpose

`github.com/Trysac/u1403-go-mcp-prometheus` is a small, dependency-free Go library intended to provide the query-safety layer for an MCP server in front of Prometheus: bounded PromQL queries (range, resolution, max series), safe query templates and an audit log. The package is planned under the name `gomcpprometheus`.

## Shape

```text
caller code --> package gomcpprometheus (repository root)
                    |
                    +-- pure functions, no I/O, no global mutable state (planned)
                    +-- internal/ (optional private helpers)
```

- **Public API**: every exported identifier of the root package. This revision exports none.
- **Errors**: invalid input is intended to return an error; exported sentinel errors will let callers branch with `errors.Is`. The library is intended never to panic on input, print or exit.
- **Side effects**: none in the planned domain layer. The audit writer takes an `io.Writer` rather than opening resources. The MCP stdio server and the Prometheus HTTP client are outside this revision.

## Quality contract

`scripts/check` is the intended single definition of the gates; `fabrica.json` tells the factory and CI how to run it. See [TESTING.md](TESTING.md).

## Decisions

Architecture decisions are recorded in [decisions/](decisions/) as numbered ADRs.
