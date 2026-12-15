package gomcpprometheus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"time"
)

// AuditEntry is one audit record for a tool call. It never contains sample values.
type AuditEntry struct {
	Time        time.Time `json:"time"`
	Tool        string    `json:"tool"`
	QueryHash   string    `json:"query_hash"`
	Range       string    `json:"range"`
	Step        string    `json:"step"`
	SeriesCount int       `json:"series_count"`
	DurationMS  int64     `json:"duration_ms"`
	Verdict     string    `json:"verdict"`
}

// HashQuery returns the hex SHA-256 of a PromQL query.
func HashQuery(query string) string {
	sum := sha256.Sum256([]byte(query))
	return hex.EncodeToString(sum[:])
}

// WriteAudit writes one JSON line for entry to w.
func WriteAudit(w io.Writer, entry AuditEntry) error {
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	_, err = w.Write(append(line, '\n'))
	return err
}
