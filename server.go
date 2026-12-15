package gomcpprometheus

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Client is a minimal Prometheus HTTP API client.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

type promResponse struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data"`
	Error  string          `json:"error"`
}

// Get calls a Prometheus API path and returns the raw data field.
func (c *Client) Get(path string, v url.Values) (json.RawMessage, error) {
	h := c.HTTP
	if h == nil {
		h = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := h.Get(strings.TrimRight(c.BaseURL, "/") + path + "?" + v.Encode())
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var pr promResponse
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return nil, fmt.Errorf("prometheus: bad response: %w", err)
	}
	if pr.Status != "success" {
		return nil, fmt.Errorf("prometheus: %s", pr.Error)
	}
	return pr.Data, nil
}

// SeriesCount returns how many series match a selector.
func (c *Client) SeriesCount(selector string) (int, error) {
	d, err := c.Get("/api/v1/series", url.Values{"match[]": {selector}})
	if err != nil {
		return 0, err
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(d, &arr); err != nil {
		return 0, err
	}
	return len(arr), nil
}

var promKeywords = map[string]bool{"by": true, "without": true, "on": true, "ignoring": true,
	"group_left": true, "group_right": true, "and": true, "or": true, "unless": true,
	"offset": true, "bool": true}

func isIdent(b byte) bool {
	return b == '_' || b == ':' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// ParseSelectors validates the shape of a PromQL query and returns its vector selectors.
func ParseSelectors(q string) ([]string, error) {
	if strings.TrimSpace(q) == "" {
		return nil, errors.New("empty query")
	}
	var sels []string
	depth := 0
	i := 0
	for i < len(q) {
		ch := q[i]
		switch {
		case ch == '"' || ch == '\'' || ch == '`':
			j := i + 1
			for j < len(q) && q[j] != ch {
				if q[j] == '\\' && ch != '`' {
					j++
				}
				j++
			}
			if j >= len(q) {
				return nil, errors.New("unterminated string")
			}
			i = j + 1
		case ch == '(':
			depth++
			i++
		case ch == ')':
			depth--
			if depth < 0 {
				return nil, errors.New("unbalanced parentheses")
			}
			i++
		case ch == '[':
			j := strings.IndexByte(q[i:], ']')
			if j < 0 {
				return nil, errors.New("unterminated range")
			}
			i += j + 1
		case ch == '{' || (isIdent(ch) && !(ch >= '0' && ch <= '9')):
			start := i
			name := ""
			if ch != '{' {
				for i < len(q) && isIdent(q[i]) {
					i++
				}
				name = q[start:i]
			}
			k := i
			for k < len(q) && q[k] == ' ' {
				k++
			}
			if name != "" && promKeywords[name] {
				if k < len(q) && q[k] == '(' {
					e := strings.IndexByte(q[k:], ')')
					if e < 0 {
						return nil, errors.New("unbalanced parentheses")
					}
					i = k + e + 1
				}
				continue
			}
			if k < len(q) && q[k] == '(' && name != "" {
				continue
			}
			end := i
			if k < len(q) && q[k] == '{' {
				j := k + 1
				for j < len(q) && q[j] != '}' {
					if q[j] == '"' {
						j++
						for j < len(q) && q[j] != '"' {
							if q[j] == '\\' {
								j++
							}
							j++
						}
					}
					j++
				}
				if j >= len(q) {
					return nil, errors.New("unterminated selector")
				}
				end = j + 1
			} else if name == "" {
				return nil, errors.New("bad selector")
			}
			sels = append(sels, q[start:end])
			i = end
		case ch >= '0' && ch <= '9':
			for i < len(q) && (isIdent(q[i]) || q[i] == '.') {
				i++
			}
		default:
			i++
		}
	}
	if depth != 0 {
		return nil, errors.New("unbalanced parentheses")
	}
	if len(sels) == 0 {
		return nil, errors.New("no selector in query")
	}
	return sels, nil
}

// Server is an MCP stdio server exposing bounded Prometheus tools.
type Server struct {
	Prom   *Client
	Limits Limits
	Audit  io.Writer
	mu     sync.Mutex
}

type rpcReq struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func schema(props string, req string) json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{` + props + `},"required":[` + req + `]}`)
}

const strP = `{"type":"string"}`

func toolList() []map[string]any {
	return []map[string]any{
		{"name": "query_instant", "description": "Run a bounded instant PromQL query", "inputSchema": schema(`"query":`+strP, `"query"`)},
		{"name": "query_range", "description": "Run a bounded range PromQL query", "inputSchema": schema(`"query":`+strP+`,"range":`+strP+`,"step":`+strP, `"query","range","step"`)},
		{"name": "list_metrics", "description": "List metric names", "inputSchema": schema("", "")},
		{"name": "run_template", "description": "Run a safe query template (error_rate, latency_percentile)", "inputSchema": schema(`"template":`+strP+`,"params":{"type":"object"}`, `"template"`)},
	}
}

// Serve reads newline-delimited JSON-RPC from r and writes responses to w.
func (s *Server) Serve(r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	enc := json.NewEncoder(w)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req rpcReq
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": nil, "error": map[string]any{"code": -32700, "message": "parse error"}})
			continue
		}
		if len(req.ID) == 0 {
			continue
		}
		var result any
		var rerr map[string]any
		switch req.Method {
		case "initialize":
			result = map[string]any{"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{"tools": map[string]any{}},
				"serverInfo":   map[string]any{"name": "go-mcp-prometheus", "version": "0.1.0"}}
		case "ping":
			result = map[string]any{}
		case "tools/list":
			result = map[string]any{"tools": toolList()}
		case "tools/call":
			var p struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			if err := json.Unmarshal(req.Params, &p); err != nil {
				rerr = map[string]any{"code": -32602, "message": "invalid params"}
				break
			}
			result = s.CallTool(p.Name, p.Arguments)
		default:
			rerr = map[string]any{"code": -32601, "message": "method not found"}
		}
		msg := map[string]any{"jsonrpc": "2.0", "id": req.ID}
		if rerr != nil {
			msg["error"] = rerr
		} else {
			msg["result"] = result
		}
		if err := enc.Encode(msg); err != nil {
			return err
		}
	}
	return sc.Err()
}

func str(a map[string]any, k string) string {
	v, _ := a[k].(string)
	return v
}

// CallTool runs one tool and always writes one audit line.
func (s *Server) CallTool(name string, args map[string]any) map[string]any {
	start := time.Now()
	var query, rng, step string
	series := 0
	verdict := "ok"
	text, err := func() (string, error) {
		switch name {
		case "query_instant":
			query = str(args, "query")
			return s.instant(query, &series)
		case "query_range":
			query, rng, step = str(args, "query"), str(args, "range"), str(args, "step")
			return s.ranged(query, rng, step, &series)
		case "list_metrics":
			d, err := s.Prom.Get("/api/v1/label/__name__/values", url.Values{})
			var arr []json.RawMessage
			_ = json.Unmarshal(d, &arr)
			series = len(arr)
			return string(d), err
		case "run_template":
			params, _ := args["params"].(map[string]any)
			q, err := BuildTemplate(str(args, "template"), params)
			if err != nil {
				return "", err
			}
			query = q
			return s.instant(q, &series)
		}
		return "", fmt.Errorf("unknown tool %q", name)
	}()
	if err != nil {
		verdict = "rejected: " + err.Error()
		if !errors.Is(err, ErrLimitExceeded) && !errors.Is(err, ErrInvalidParam) {
			verdict = "error"
		}
	}
	if s.Audit != nil {
		s.mu.Lock()
		_ = WriteAudit(s.Audit, AuditEntry{Time: start.UTC(), Tool: name, QueryHash: HashQuery(query),
			Range: rng, Step: step, SeriesCount: series, DurationMS: time.Since(start).Milliseconds(), Verdict: verdict})
		s.mu.Unlock()
	}
	if err != nil {
		return map[string]any{"isError": true, "content": []map[string]any{{"type": "text", "text": err.Error()}}}
	}
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}}
}

func (s *Server) checkSelectors(q string) error {
	sels, err := ParseSelectors(q)
	if err != nil {
		return fmt.Errorf("%w: parse: %v", ErrLimitExceeded, err)
	}
	total := 0
	for _, sel := range sels {
		n, err := s.Prom.SeriesCount(sel)
		if err != nil {
			return err
		}
		total += n
		if err := s.Limits.CheckSeries(total); err != nil {
			return err
		}
	}
	return nil
}

func countResult(d json.RawMessage) int {
	var r struct {
		Result []json.RawMessage `json:"result"`
	}
	_ = json.Unmarshal(d, &r)
	return len(r.Result)
}

func (s *Server) instant(q string, series *int) (string, error) {
	if err := s.checkSelectors(q); err != nil {
		return "", err
	}
	d, err := s.Prom.Get("/api/v1/query", url.Values{"query": {q}})
	*series = countResult(d)
	return string(d), err
}

func (s *Server) ranged(q, rng, step string, series *int) (string, error) {
	rd, err := time.ParseDuration(rng)
	if err != nil {
		return "", fmt.Errorf("%w: bad range", ErrLimitExceeded)
	}
	sd, err := time.ParseDuration(step)
	if err != nil {
		return "", fmt.Errorf("%w: bad step", ErrLimitExceeded)
	}
	if err := s.Limits.CheckRange(rd, sd); err != nil {
		return "", err
	}
	if err := s.checkSelectors(q); err != nil {
		return "", err
	}
	now := time.Now()
	d, err := s.Prom.Get("/api/v1/query_range", url.Values{"query": {q},
		"start": {strconv.FormatInt(now.Add(-rd).Unix(), 10)},
		"end":   {strconv.FormatInt(now.Unix(), 10)},
		"step":  {strconv.FormatFloat(sd.Seconds(), 'f', -1, 64)}})
	*series = countResult(d)
	return string(d), err
}
