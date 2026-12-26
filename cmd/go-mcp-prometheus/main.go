// Command go-mcp-prometheus serves bounded Prometheus tools over MCP stdio.
package main

import (
	"fmt"
	"os"

	gomcp "github.com/Trysac/u1403-go-mcp-prometheus"
)

func main() {
	url := os.Getenv("PROMETHEUS_URL")
	if url == "" {
		url = "http://localhost:9090"
	}
	s := &gomcp.Server{Prom: &gomcp.Client{BaseURL: url}, Limits: gomcp.DefaultLimits(), Audit: os.Stderr}
	if err := s.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
