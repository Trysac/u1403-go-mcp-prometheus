# Validate PromQL limits and templates before querying Prometheus

Status: accepted (generated, pending human review)

## Context

Agents can overload Prometheus with huge ranges, tiny steps or high-cardinality selectors, and free-form PromQL allows injection.

## Decision

Enforce range, step and series limits in pure functions, expose only typed safe templates validated by an allow-list, and write one audit line per call with a query hash and no sample values.

## Consequences

Callers get deterministic, testable rejection before any network call; arbitrary PromQL is not accepted through templates; the MCP server and HTTP client are a later step.
