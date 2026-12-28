//go:build linux

package scanner

import "testing"

func TestParseAddr(t *testing.T) {
	cases := []struct {
		in   string
		ip   string
		port int
	}{
		{"0100007F:1F90", "127.0.0.1", 8080},
		{"00000000:0016", "0.0.0.0", 22},
		{"00000000000000000000000000000000:0050", "::", 80},
		{"00000000000000000000000001000000:1538", "::1", 5432},
		{"0000000000000000FFFF00000100007F:0050", "127.0.0.1", 80}, // v4-mapped
	}
	for _, c := range cases {
		ip, port, err := parseAddr(c.in)
		if err != nil || ip != c.ip || port != c.port {
			t.Errorf("parseAddr(%q) = %q, %d, %v; want %q, %d", c.in, ip, port, err, c.ip, c.port)
		}
	}
}
