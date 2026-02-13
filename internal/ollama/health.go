package ollama

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

type HealthStatus int

const (
	HealthOK HealthStatus = iota
	HealthRefused
	HealthTimeout
	HealthDNS
	HealthHTTPError
	HealthUnknown
)

func (h HealthStatus) String() string {
	switch h {
	case HealthOK:
		return "healthy"
	case HealthRefused:
		return "connection refused"
	case HealthTimeout:
		return "timeout"
	case HealthDNS:
		return "DNS resolution failed"
	case HealthHTTPError:
		return "HTTP error"
	case HealthUnknown:
		return "unknown error"
	default:
		return "unknown"
	}
}

type HealthResult struct {
	Status  HealthStatus
	Detail  string
	Latency time.Duration
}

// CheckHealth probes an endpoint and classifies the result.
func CheckHealth(host string, port int) HealthResult {
	url := fmt.Sprintf("http://%s:%d/api/tags", host, port)
	client := &http.Client{Timeout: 5 * time.Second}

	start := time.Now()
	resp, err := client.Get(url)
	latency := time.Since(start)

	if err != nil {
		return classifyError(err, latency)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return HealthResult{Status: HealthOK, Latency: latency}
	}

	return HealthResult{
		Status: HealthHTTPError,
		Detail: fmt.Sprintf("HTTP %d", resp.StatusCode),
	}
}

func classifyError(err error, latency time.Duration) HealthResult {
	errStr := err.Error()

	if strings.Contains(errStr, "connection refused") {
		return HealthResult{Status: HealthRefused, Detail: "connection refused — is ollama running?"}
	}

	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return HealthResult{Status: HealthTimeout, Detail: "request timed out", Latency: latency}
	}

	var dnsErr *net.DNSError
	if strings.Contains(errStr, "no such host") || isDNSError(err, &dnsErr) {
		return HealthResult{Status: HealthDNS, Detail: "DNS resolution failed"}
	}

	return HealthResult{Status: HealthUnknown, Detail: errStr}
}

func isDNSError(err error, target **net.DNSError) bool {
	// Simple type assertion without errors.As to avoid import
	if e, ok := err.(*net.DNSError); ok {
		*target = e
		return true
	}
	return false
}
