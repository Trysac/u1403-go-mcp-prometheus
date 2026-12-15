# Project record

## Objective

Provide a Go library that lets an MCP server for Prometheus validate every PromQL query against configurable limits on range, resolution and estimated series count, offer safe typed query templates that cannot inject arbitrary PromQL, and write one JSON audit line per call without sample values.

## Scope

- In scope: the domain logic of the query limits, the typed templates, and the audit writer, as exposed by the public API documented in [README.md](../README.md), documented and tested.
- Out of scope: the MCP stdio server (tools query_instant, query_range, list_metrics, run_template), the HTTP client to Prometheus, the MCP conformance check, and tests against a live Prometheus (enabled only when PROMETHEUS_URL is set). These are not part of this revision. Anything that needs dependencies or I/O beyond the standard library requires an accepted ADR.

## Timeline

| Date | Event |
|---|---|
| 2026 | Repository created from the factory utility template. |

## Effort metrics

Measured values only; a value that has not been measured stays "pending measurement".

| Metric | Value |
|---|---|
| Tokens (input / output) | 134060 / 543469 |
| Hours (human) | pending measurement |
| Cost (USD) | 0.3281 |

## Factory run u1403 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-15 | generation | claude-haiku-5-5 | yes | 967 | 128000 | 5450 | 0 | 0.0326 |
| 2026-12-15 | generation | claude-haiku-5-5 | yes | 967 | 128000 | 0 | 5450 | 0.0321 |
| 2026-12-15 | generation | claude-haiku-5-5 | yes | 967 | 128000 | 5450 | 0 | 0.0326 |
| 2026-12-15 | generation | claude-haiku-5-5 | yes | 967 | 128000 | 0 | 5450 | 0.0321 |
| 2026-12-15 | generation | claude-haiku-5-5 | yes | 967 | 2879 | 5449 | 0 | 0.0013 |
| 2026-12-15 | fix-1 | claude-sonnet-5-5 | yes | 14 | 2898 | 7336 | 32028 | 0.0308 |
| 2026-12-15 | audit | claude-sonnet-5-5 | yes | 6 | 856 | 6509 | 6114 | 0.0176 |
| 2026-12-15 | fix-2 | claude-sonnet-5-5 | yes | 12 | 19221 | 23748 | 74479 | 0.1473 |
| 2026-12-15 | docs | claude-haiku-5-5 | yes | 5672 | 5615 | 0 | 0 | 0.0017 |

Total: $0.3281. Prices: Anthropic list prices. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).

### Run summary

| Field | Value |
|---|---|
| Configuration | config-3 |
| Generation model | claude-haiku-5-5 |
| Generation effort | low |
| Fix rounds | 2 |
| Elapsed (queue to ready) | 311.5 min |

| Round | Gate results |
|---|---|
| 0 | format ok, vet ok, security ok, semgrep ok, tests failed |
| 1 | format ok, vet ok, security ok, semgrep ok, tests ok, docs ok, secrets ok, vulnerabilities ok, osv ok |
| 2 | format ok, vet ok, security ok, semgrep ok, tests ok, docs ok, secrets ok, vulnerabilities ok, osv ok |
