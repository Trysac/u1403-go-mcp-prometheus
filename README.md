# go-mcp-prometheus

[![Go Reference](https://pkg.go.dev/badge/github.com/Trysac/u1403-go-mcp-prometheus.svg)](https://pkg.go.dev/github.com/Trysac/u1403-go-mcp-prometheus)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![CI](https://github.com/Trysac/u1403-go-mcp-prometheus/actions/workflows/ci.yml/badge.svg)](https://github.com/Trysac/u1403-go-mcp-prometheus/actions/workflows/ci.yml)

MCP server for Prometheus with bounded PromQL queries (range, resolution, max series), safe query templates and an audit log

## Problem

An AI agent that can query Prometheus without restriction can overload it with very long time ranges, very fine steps or selectors that match a huge number of series. Operators who expose Prometheus to such an agent currently have no per-query limits and no per-call record of what was asked. This library is meant to validate each PromQL query against configurable limits, offer typed safe query templates and write one audit line per call. In this revision the validation, template and audit code is not yet present, so the problem is described as the target, not as delivered behavior.

## Install

```sh
go get github.com/Trysac/u1403-go-mcp-prometheus
```

Requires Go 1.23 or newer. No dependencies outside the standard library.

## Usage

The repository currently exports no identifiers, so no Go usage example can compile against it yet. To list the public surface of the module as it exists:

```sh
go doc github.com/Trysac/u1403-go-mcp-prometheus
```

## Public API

No exported functions, types, sentinel errors, limits or options exist in this revision. The planned surface, taken from the specification, covers:

- limit checks for query range, step (minimum resolution) and estimated series count;
- typed query templates (for example error rate and latency percentile) that cannot carry arbitrary PromQL;
- an audit writer that emits one JSON line per call with time, tool, query hash, range, step, series count, duration and verdict, without sample values.

The MCP stdio server and the HTTP client to Prometheus are not part of this revision. Error names and default limits will be documented here once they are implemented.

## Documentation

- [Architecture](docs/ARCHITECTURE.md) and [decisions](docs/decisions/)
- [Testing](docs/TESTING.md) and [security](docs/SECURITY.md)
- [Project record](docs/PROJECT.md) and [stack](docs/STACK.md)
- [Changelog](CHANGELOG.md) and [contributing guide](CONTRIBUTING.md)

Security model and known limits: [docs/SECURITY.md](docs/SECURITY.md).

## License

[MIT](LICENSE) (c) 2026 Miguel Gomez
