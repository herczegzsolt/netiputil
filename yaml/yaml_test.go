package yaml

import (
	"net/netip"
	"testing"

	"github.com/goccy/go-yaml"
)

type Config struct {
	Server   netip.AddrPort `yaml:"server"`
	Upstream netip.Addr     `yaml:"upstream"`
}

func TestUnmarshalAddrPort(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    netip.AddrPort
		wantErr bool
	}{
		{"ipv4-with-port", "server: 192.0.2.1:8080\nupstream: 10.0.0.1", netip.MustParseAddrPort("192.0.2.1:8080"), false},
		{"ipv6-with-port", "server: \"[2001:db8::1]:443\"\nupstream: \"::1\"", netip.MustParseAddrPort("[2001:db8::1]:443"), false},
		{"port-only", "server: \":1337\"\nupstream: 0.0.0.0", netip.AddrPortFrom(netip.Addr{}, 1337), false},
		{"invalid", "server: invalid\nupstream: 10.0.0.1", netip.AddrPort{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfg Config
			err := yaml.Unmarshal([]byte(tt.input), &cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && cfg.Server != tt.want {
				t.Errorf("Unmarshal() server = %v, want %v", cfg.Server, tt.want)
			}
		})
	}
}

func TestUnmarshalAddr(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    netip.Addr
		wantErr bool
	}{
		{"ipv4", "server: 192.0.2.1:8080\nupstream: 10.0.0.1", netip.MustParseAddr("10.0.0.1"), false},
		{"ipv6", "server: \"[::1]:80\"\nupstream: \"2001:db8::1\"", netip.MustParseAddr("2001:db8::1"), false},
		{"ipv6-bracketed", "server: \":80\"\nupstream: \"[::1]\"", netip.MustParseAddr("::1"), false},
		{"invalid", "server: \":80\"\nupstream: invalid", netip.Addr{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cfg Config
			err := yaml.Unmarshal([]byte(tt.input), &cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("Unmarshal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && cfg.Upstream != tt.want {
				t.Errorf("Unmarshal() upstream = %v, want %v", cfg.Upstream, tt.want)
			}
		})
	}
}

func TestMarshalAddrPort(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{
			"ipv4",
			Config{Server: netip.MustParseAddrPort("192.0.2.1:8080"), Upstream: netip.MustParseAddr("10.0.0.1")},
			"192.0.2.1:8080",
		},
		{
			"ipv6",
			Config{Server: netip.MustParseAddrPort("[2001:db8::1]:443"), Upstream: netip.MustParseAddr("::1")},
			"[2001:db8::1]:443",
		},
		{
			"port-only",
			Config{Server: netip.AddrPortFrom(netip.Addr{}, 1337), Upstream: netip.Addr{}},
			":1337",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := yaml.Marshal(&tt.cfg)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			var result Config
			if err := yaml.Unmarshal(data, &result); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if result.Server != tt.cfg.Server {
				t.Errorf("roundtrip server = %v, want %v", result.Server, tt.cfg.Server)
			}
		})
	}
}

func TestMarshalAddr(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{
			"ipv4",
			Config{Server: netip.MustParseAddrPort("127.0.0.1:80"), Upstream: netip.MustParseAddr("10.0.0.1")},
			"10.0.0.1",
		},
		{
			"ipv6",
			Config{Server: netip.MustParseAddrPort("[::1]:80"), Upstream: netip.MustParseAddr("2001:db8::1")},
			"2001:db8::1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := yaml.Marshal(&tt.cfg)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}
			var result Config
			if err := yaml.Unmarshal(data, &result); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if result.Upstream != tt.cfg.Upstream {
				t.Errorf("roundtrip upstream = %v, want %v", result.Upstream, tt.cfg.Upstream)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	original := Config{
		Server:   netip.MustParseAddrPort("[2001:db8::1]:8443"),
		Upstream: netip.MustParseAddr("192.168.1.1"),
	}

	data, err := yaml.Marshal(&original)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var result Config
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if result != original {
		t.Errorf("roundtrip = %+v, want %+v", result, original)
	}
}
