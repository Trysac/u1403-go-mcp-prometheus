package gomcpprometheus_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Trysac/u1403-go-mcp-prometheus"
)

func TestCheckRange(t *testing.T) {
	l := gomcpprometheus.DefaultLimits()
	tests := []struct {
		name      string
		rng, step time.Duration
		bad       bool
	}{
		{"ok", time.Hour, time.Minute, false},
		{"zero range", 0, time.Minute, true},
		{"too long", 48 * time.Hour, time.Minute, true},
		{"step too fine", time.Hour, time.Second, true},
		{"step over range", time.Minute, time.Hour, true},
	}
	for _, tt := range tests {
		err := l.CheckRange(tt.rng, tt.step)
		if (err != nil) != tt.bad || (tt.bad && !errors.Is(err, gomcpprometheus.ErrLimitExceeded)) {
			t.Fatalf("%s: err = %v", tt.name, err)
		}
	}
}

func TestCheckSeries(t *testing.T) {
	l := gomcpprometheus.DefaultLimits()
	if l.CheckSeries(10) != nil {
		t.Fatal("expected ok")
	}
	if l.CheckSeries(-1) == nil || l.CheckSeries(1001) == nil {
		t.Fatal("expected rejection")
	}
}

func TestTemplates(t *testing.T) {
	q, err := gomcpprometheus.ErrorRate("api")
	if err != nil || !strings.Contains(q, `job="api"`) {
		t.Fatalf("got %q %v", q, err)
	}
	if _, err := gomcpprometheus.ErrorRate(`a"} or up{x="`); !errors.Is(err, gomcpprometheus.ErrInvalidParam) {
		t.Fatal("injection accepted")
	}
	q, err = gomcpprometheus.LatencyPercentile("api", 0.95)
	if err != nil || !strings.Contains(q, "0.9500") {
		t.Fatalf("got %q %v", q, err)
	}
	if _, err := gomcpprometheus.LatencyPercentile("a b", 0.5); err == nil {
		t.Fatal("bad job accepted")
	}
	for _, v := range []float64{0, 1.5, -1} {
		if _, err := gomcpprometheus.LatencyPercentile("api", v); err == nil {
			t.Fatal("bad quantile accepted")
		}
	}
}

func TestAudit(t *testing.T) {
	if len(gomcpprometheus.HashQuery("up")) != 64 {
		t.Fatal("hash length")
	}
	var buf bytes.Buffer
	e := gomcpprometheus.AuditEntry{Time: time.Unix(0, 0), Tool: "query_instant", Verdict: "ok"}
	if err := gomcpprometheus.WriteAudit(&buf, e); err != nil {
		t.Fatal(err)
	}
	var got gomcpprometheus.AuditEntry
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil || got.Tool != "query_instant" {
		t.Fatalf("got %v %v", got, err)
	}
}
