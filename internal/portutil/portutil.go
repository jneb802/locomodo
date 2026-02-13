package portutil

import (
	"fmt"
	"net"
	"time"
)

// IsInUse checks if a TCP port is currently listening on the given address.
func IsInUse(host string, port int) bool {
	addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
	conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// CheckAll returns a map of port -> in-use for the given ports.
func CheckAll(host string, ports []int) map[int]bool {
	result := make(map[int]bool, len(ports))
	for _, p := range ports {
		result[p] = IsInUse(host, p)
	}
	return result
}

// FindOpen finds an open TCP port starting from the given port.
func FindOpen(host string, startPort int) (int, error) {
	for p := startPort; p < startPort+100; p++ {
		if !IsInUse(host, p) {
			return p, nil
		}
	}
	return 0, fmt.Errorf("no open port found in range %d-%d", startPort, startPort+99)
}
