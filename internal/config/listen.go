package config

import (
	"net"
	"strings"
)

// IsLoopbackListenAddr reports whether addr names only a loopback interface.
// harnessd's bearer credential is suitable for loopback HTTP; it must never
// become a cleartext network credential.
func IsLoopbackListenAddr(addr string) bool {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || host == "" || port == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
