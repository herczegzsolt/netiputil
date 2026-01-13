package netiputil

import (
	"net/netip"
	"testing"
)

var rejectTests = []struct {
	name string
	str  string
}{
	{"invalid", "invalid"},
	{"just-brackets", "[]"},
	{"invalid-port", ":inv"},
	{"port-too-big", ":65536"},
	{"port-negative", ":-1"},
	{"ipv4-with-big-port", "192.0.2.1:65536"},
	{"ipv6-with-big-port", "[2001:db8::1]:65536"},
	{"ipv4-bracketed", "[192.0.2.1]"},
	{"ipv4-port-bracketed", "[192.0.2.1]:1337"},
	{"ipv6-unbracketed", "2001:db8:0:0:0:0:0:1:1337"},
	{"ipv6-default-unbracketed", ":::1337"},
}

var addrTests = []struct {
	name string
	addr netip.Addr
	str  string
}{
	{"zero", netip.Addr{}, ""},
	{"ipv4", netip.MustParseAddr("192.0.2.1"), "192.0.2.1"},
	{"ipv6", netip.MustParseAddr("2001:db8::1"), "2001:db8::1"},
	{"ipv4-unspecified", netip.MustParseAddr("0.0.0.0"), "0.0.0.0"},
	{"ipv6-unspecified", netip.MustParseAddr("::"), "::"},
	{"ipv4-mapped-ipv6", netip.MustParseAddr("::ffff:192.0.2.1"), "::ffff:192.0.2.1"},
	{"ipv6-zone", netip.MustParseAddr("fe80:db8::1%eth0"), "fe80:db8::1%eth0"},
}

var addrAltTests = []struct {
	name string
	addr netip.Addr
	str  string
}{
	{"ipv6-bracketed", netip.MustParseAddr("2001:db8::1"), "[2001:db8::1]"},
	{"ipv6-unspecified-bracketed", netip.MustParseAddr("::"), "[::]"},
	{"ipv4-mapped-stdform", netip.MustParseAddr("::ffff:192.0.2.1"), "::ffff:c000:201"},
	{"ipv6-mapped-bracketed", netip.MustParseAddr("::ffff:192.0.2.1"), "[::ffff:192.0.2.1]"},
	{"ipv6-zone-bracketed", netip.MustParseAddr("fe80:db8::1%eth0"), "[fe80:db8::1%eth0]"},
	{"ipv4-whitespace", netip.MustParseAddr("192.0.2.1"), "  192.0.2.1  "},
	{"ipv6-whitespace", netip.MustParseAddr("2001:db8::1"), "  2001:db8::1  "},
}

var addrPortTests = []struct {
	name  string
	addrp netip.AddrPort
	str   string
}{
	{"port-only", netip.AddrPortFrom(netip.Addr{}, 1337), ":1337"},
	{"ipv4-with-port", netip.MustParseAddrPort("192.0.2.1:1337"), "192.0.2.1:1337"},
	{"ipv6-with-port", netip.MustParseAddrPort("[2001:db8::1]:1337"), "[2001:db8::1]:1337"},
	{"ipv4-mapped-with-port", netip.MustParseAddrPort("[::ffff:192.0.2.1]:1337"), "[::ffff:192.0.2.1]:1337"},
	{"ipv6-zone-with-port", netip.MustParseAddrPort("[fe80:db8::1%eth0]:1337"), "[fe80:db8::1%eth0]:1337"},
}

var addrPortAltTests = []struct {
	name  string
	addrp netip.AddrPort
	str   string
}{
	{"colon", netip.AddrPort{}, ":"},
	{"colon-zero", netip.AddrPort{}, ":0"},
	{"ipv4-trailing-colon", netip.AddrPortFrom(netip.MustParseAddr("192.0.2.1"), 0), "192.0.2.1:"},
	{"ipv6-bracketed-trailing-colon", netip.AddrPortFrom(netip.MustParseAddr("2001:db8::1"), 0), "[2001:db8::1]:"},
	{"ipv4-mapped-stdform-port", netip.MustParseAddrPort("[::ffff:192.0.2.1]:1337"), "[::ffff:c000:201]:1337"},
	{"ipv4-whitespace-port", netip.MustParseAddrPort("192.0.2.1:1337"), "  192.0.2.1:1337  "},
	{"ipv6-whitespace-port", netip.MustParseAddrPort("[2001:db8::1]:1337"), "  [2001:db8::1]:1337  "},
}

func TestAddrString(t *testing.T) {
	for _, tt := range addrTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddrString(tt.addr); got != tt.str {
				t.Errorf("AddrString() = %q, want %q", got, tt.str)
			}
		})
	}
}

func TestStringAddr(t *testing.T) {
	for _, tt := range append(addrTests, addrAltTests...) {
		t.Run(tt.name, func(t *testing.T) {
			got, err := StringAddr(tt.str)
			if err != nil {
				t.Errorf("StringAddr(%q) error = %v", tt.str, err)
				return
			}
			if got != tt.addr {
				t.Errorf("StringAddr(%q) = %v, want %v", tt.str, got, tt.addr)
			}
		})
	}

	for _, tt := range rejectTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := StringAddr(tt.str)
			if err == nil {
				t.Errorf("StringAddr(%q) expected error", tt.str)
			}
		})
	}

	for _, tt := range append(addrPortTests, addrPortAltTests...) {
		t.Run(tt.name, func(t *testing.T) {
			_, err := StringAddr(tt.str)
			if err == nil {
				t.Errorf("StringAddr(%q) expected error", tt.str)
			}
		})
	}
}

func TestAddrPortString(t *testing.T) {
	for _, tt := range addrTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddrPortString(netip.AddrPortFrom(tt.addr, 0)); got != tt.str {
				t.Errorf("AddrString() = %q, want %q", got, tt.str)
			}
		})
	}
	for _, tt := range addrPortTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AddrPortString(tt.addrp); got != tt.str {
				t.Errorf("AddrPortString() = %q, want %q", got, tt.str)
			}
		})
	}

}

func TestStringAddrPort(t *testing.T) {
	for _, tt := range append(addrTests, addrAltTests...) {
		t.Run(tt.name, func(t *testing.T) {
			got, err := StringAddrPort(tt.str)
			if err != nil {
				t.Errorf("StringAddr(%q) error = %v", tt.str, err)
				return
			}
			if got != netip.AddrPortFrom(tt.addr, 0) {
				t.Errorf("StringAddr(%q) = %v, want %v", tt.str, got, tt.addr)
			}
		})
	}

	for _, tt := range append(addrPortTests, addrPortAltTests...) {
		t.Run(tt.name, func(t *testing.T) {
			got, err := StringAddrPort(tt.str)
			if err != nil {
				t.Errorf("StringAddrPort(%q) error = %v", tt.str, err)
				return
			}
			if got != tt.addrp {
				t.Errorf("StringAddrPort(%q) = %v, want %v", tt.str, got, tt.addrp)
			}
		})
	}

	for _, tt := range rejectTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := StringAddrPort(tt.str)
			if err == nil {
				t.Errorf("StringAddrPort(%q) expected error", tt.str)
			}
		})
	}
}

func TestPortString(t *testing.T) {
	tests := []struct {
		port uint16
		want string
	}{
		{0, ""},
		{1337, "1337"},
		{80, "80"},
		{65535, "65535"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := PortString(tt.port); got != tt.want {
				t.Errorf("PortString(%d) = %q, want %q", tt.port, got, tt.want)
			}
		})
	}
}

func TestStringPort(t *testing.T) {
	tests := []struct {
		s       string
		want    uint16
		wantErr bool
	}{
		{"", 0, false},
		{"0", 0, false},
		{"1337", 1337, false},
		{"80", 80, false},
		{"65535", 65535, false},
		{"abc", 0, true},
		{"65536", 0, true},
		{"-1", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			got, err := StringPort(tt.s)
			if (err != nil) != tt.wantErr {
				t.Errorf("StringPort(%q) error = %v, wantErr %v", tt.s, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("StringPort(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}
