// Package gomcpprometheus is a small, dependency-free Go library: MCP server for Prometheus with bounded PromQL queries (range, resolution, max series), safe query templates and an audit log
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package gomcpprometheus
