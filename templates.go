package gomcpprometheus

import (
	"errors"
	"fmt"
	"regexp"
)

// ErrInvalidParam is returned when a template parameter is not safe.
var ErrInvalidParam = errors.New("gomcpprometheus: invalid template parameter")

var labelValuePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}\z`)

// ErrorRate builds a safe error-rate PromQL query for a job.
//
// The job value is validated against a strict allow-list so that it cannot
// inject arbitrary PromQL.
func ErrorRate(job string) (string, error) {
	if !labelValuePattern.MatchString(job) {
		return "", fmt.Errorf("%w: job", ErrInvalidParam)
	}
	return fmt.Sprintf(`sum(rate(http_requests_total{job="%s",code=~"5.."}[5m])) / sum(rate(http_requests_total{job="%s"}[5m]))`, job, job), nil
}

// LatencyPercentile builds a safe latency percentile query for a job.
//
// quantile must be in (0,1] and is formatted with a fixed precision.
func LatencyPercentile(job string, quantile float64) (string, error) {
	if !labelValuePattern.MatchString(job) {
		return "", fmt.Errorf("%w: job", ErrInvalidParam)
	}
	if !(quantile > 0 && quantile <= 1) {
		return "", fmt.Errorf("%w: quantile", ErrInvalidParam)
	}
	return fmt.Sprintf(`histogram_quantile(%.4f, sum by (le) (rate(http_request_duration_seconds_bucket{job="%s"}[5m])))`, quantile, job), nil
}

// BuildTemplate dispatches a named template with typed parameters.
func BuildTemplate(name string, params map[string]any) (string, error) {
	job, ok := params["job"].(string)
	if !ok {
		return "", fmt.Errorf("%w: job must be a string", ErrInvalidParam)
	}
	switch name {
	case "error_rate":
		return ErrorRate(job)
	case "latency_percentile":
		q, ok := params["quantile"].(float64)
		if !ok {
			return "", fmt.Errorf("%w: quantile must be a number", ErrInvalidParam)
		}
		return LatencyPercentile(job, q)
	}
	return "", fmt.Errorf("%w: unknown template", ErrInvalidParam)
}
