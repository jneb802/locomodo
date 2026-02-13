package detect

import (
	"fmt"
	"net"
)

// LANIP returns the machine's LAN IP by opening a UDP socket to a public
// address. No packets are actually sent — the OS just picks the right
// outbound interface. Works cross-platform.
func LANIP() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", fmt.Errorf("detecting LAN IP: %w", err)
	}
	defer conn.Close()

	addr := conn.LocalAddr().(*net.UDPAddr)
	return addr.IP.String(), nil
}
