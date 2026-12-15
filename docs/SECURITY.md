# Security notes

## Threat model

`github.com/Trysac/u1403-go-mcp-prometheus` is intended as a pure library without I/O. Its purpose is to limit what an AI agent can ask Prometheus to do. The threats below are listed with what is and is not covered in this revision.

### Defended (by design, to be verified by tests)

- **Overload by oversized queries**: query range, step and estimated series count are to be checked against configurable limits before any request is made. Each rejection is to have a test.
- **PromQL injection through templates**: templates take typed parameters and must not accept raw PromQL fragments. Injection tests are required by the specification.
- **Unbounded audit data**: the audit line carries a query hash, not the query text, and no sample values.

### Not defended

- **Network-level attacks and authentication**: the library opens no connections. Authentication to Prometheus and transport security belong to the future HTTP client, which is not in this revision.
- **Malicious callers of the library**: any Go code that links the package can call its functions directly; limits apply only to calls routed through the validating API.
- **Limit accuracy**: the series count is an estimate supplied by the caller or by a later component; the library cannot guarantee the real count reaching Prometheus.
- **Supply chain and CI**: the repository configuration describes standard-library-only dependencies, a `go.sum` check and vulnerability scanning in the local gates. These controls are not yet verified against code in this revision.

## Publishing

Releases are intended as git tags served through the Go module proxy and checksum database. No registry token is stored in the repository.

To report a vulnerability, see [SECURITY.md](../SECURITY.md).
