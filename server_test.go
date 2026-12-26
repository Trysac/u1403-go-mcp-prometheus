package gomcpprometheus_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	gomcp "github.com/Trysac/u1403-go-mcp-prometheus"
)

func mock(t *testing.T, series int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/series":
			items := strings.Repeat(`{"__name__":"up"},`, series)
			_, _ = w.Write([]byte(`{"status":"success","data":[` + strings.TrimSuffix(items, ",") + `]}`))
		case "/api/v1/label/__name__/values":
			_, _ = w.Write([]byte(`{"status":"success","data":["up","x"]}`))
		default:
			_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[{"value":[1,"42"]}]}}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newServer(t *testing.T, series int) (*gomcp.Server, *bytes.Buffer) {
	var audit bytes.Buffer
	m := mock(t, series)
	return &gomcp.Server{Prom: &gomcp.Client{BaseURL: m.URL}, Limits: gomcp.DefaultLimits(), Audit: &audit}, &audit
}

func TestRecordedSession(t *testing.T) {
	s, _ := newServer(t, 1)
	in := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"query_instant","arguments":{"query":"up"}}}
{"jsonrpc":"2.0","id":4,"method":"nope"}
`
	var out bytes.Buffer
	if err := s.Serve(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d responses: %s", len(lines), out.String())
	}
	for _, name := range []string{"query_instant", "query_range", "list_metrics", "run_template"} {
		if !strings.Contains(lines[1], `"`+name+`"`) {
			t.Fatalf("tool %s missing", name)
		}
	}
	if !strings.Contains(lines[0], "protocolVersion") || !strings.Contains(lines[2], "42") || !strings.Contains(lines[3], "-32601") {
		t.Fatalf("bad session: %s", out.String())
	}
}

func audit(t *testing.T, buf *bytes.Buffer) gomcp.AuditEntry {
	var e gomcp.AuditEntry
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &e); err != nil {
		t.Fatal(err)
	}
	return e
}

func isErr(r map[string]any) bool { v, _ := r["isError"].(bool); return v }

func TestAuditFields(t *testing.T) {
	s, buf := newServer(t, 1)
	r := s.CallTool("query_range", map[string]any{"query": "up", "range": "1h", "step": "1m"})
	if isErr(r) {
		t.Fatal(r)
	}
	e := audit(t, buf)
	if e.Tool != "query_range" || e.QueryHash != gomcp.HashQuery("up") || e.Range != "1h" || e.Step != "1m" ||
		e.SeriesCount != 1 || e.Verdict != "ok" || e.Time.IsZero() {
		t.Fatalf("%+v", e)
	}
	if strings.Contains(buf.String(), `"42"`) || strings.Contains(buf.String(), "value") {
		t.Fatal("sample value in audit")
	}
	if strings.Count(buf.String(), "\n") != 1 {
		t.Fatal("expected one line")
	}
}

func TestRejections(t *testing.T) {
	s, buf := newServer(t, 5000)
	cases := []map[string]any{
		{"query": "up", "range": "48h", "step": "1m"},
		{"query": "up", "range": "1h", "step": "1s"},
		{"query": "up", "range": "1h", "step": "1m"},
		{"query": "up{", "range": "1h", "step": "1m"},
	}
	for _, c := range cases {
		buf.Reset()
		if !isErr(s.CallTool("query_range", c)) {
			t.Fatalf("accepted %v", c)
		}
		if !strings.Contains(audit(t, buf).Verdict, "rejected") {
			t.Fatal("verdict")
		}
	}
	if !isErr(s.CallTool("query_instant", map[string]any{"query": "sum(rate(up[5m]))"})) {
		t.Fatal("series limit")
	}
}

func TestToolsOK(t *testing.T) {
	s, _ := newServer(t, 2)
	if isErr(s.CallTool("list_metrics", nil)) {
		t.Fatal("list_metrics")
	}
	p := map[string]any{"template": "error_rate", "params": map[string]any{"job": "api"}}
	if isErr(s.CallTool("run_template", p)) {
		t.Fatal("template")
	}
	if !isErr(s.CallTool("bogus", nil)) {
		t.Fatal("unknown tool")
	}
}

func TestTemplateInjection(t *testing.T) {
	for _, job := range []string{"a\n", "a\"b", "a{b", `a\b`, "a.b", "a:b", "", "a b"} {
		if _, err := gomcp.ErrorRate(job); err == nil {
			t.Fatalf("accepted %q", job)
		}
	}
	if _, err := gomcp.BuildTemplate("error_rate", map[string]any{"job": 5}); err == nil {
		t.Fatal("untyped")
	}
	if _, err := gomcp.BuildTemplate("latency_percentile", map[string]any{"job": "a", "quantile": "0.5"}); err == nil {
		t.Fatal("untyped quantile")
	}
	if _, err := gomcp.BuildTemplate("x", map[string]any{"job": "a"}); err == nil {
		t.Fatal("unknown")
	}
}

func TestRealPrometheus(t *testing.T) {
	url := os.Getenv("PROMETHEUS_URL")
	if url == "" {
		t.Skip("WARNING: PROMETHEUS_URL not set; skipping real Prometheus test")
	}
	s := &gomcp.Server{Prom: &gomcp.Client{BaseURL: url}, Limits: gomcp.DefaultLimits()}
	if isErr(s.CallTool("list_metrics", nil)) {
		t.Fatal("list_metrics failed")
	}
}
