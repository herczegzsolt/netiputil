// Package yaml does not provide any public identifiers.
// Importing this package will change the behavior of github.com/goccy/go-yaml
// to follow the relaxed serialization rules of `github.com/herczegzsolt/netiputil`
// for the types `netip.Addr` and `netip.AddrPort`
package yaml

import (
	"net/netip"

	"github.com/goccy/go-yaml"
	"github.com/herczegzsolt/netiputil"
)

// unmarshalAddrPort wraps netiputil.StringAddrPort
// for yaml.RegisterCustomUnmarshaler
func unmarshalAddrPort(v *netip.AddrPort, b []byte) error {
	var s string
	err := yaml.Unmarshal(b, &s)
	if err != nil {
		return err
	}

	addrp, err := netiputil.StringAddrPort(s)
	if err != nil {
		return err
	}

	*v = addrp
	return nil
}

// marshalAddrPort wraps netiputil.AddrPortString
// for yaml.RegisterCustomMarshaler
func marshalAddrPort(addrp netip.AddrPort) ([]byte, error) {
	return yaml.Marshal(netiputil.AddrPortString(addrp))
}

// unmarshalAddr wraps netiputil.StringAddr
// for yaml.RegisterCustomUnmarshaler
func unmarshalAddr(v *netip.Addr, b []byte) error {
	var s string
	err := yaml.Unmarshal(b, &s)
	if err != nil {
		return err
	}
	addr, err := netiputil.StringAddr(s)
	if err != nil {
		return err
	}
	*v = addr
	return nil
}

// marshalAddr wraps netiputil.AddrString
// for yaml.RegisterCustomMarshaler
func marshalAddr(addr netip.Addr) ([]byte, error) {
	return yaml.Marshal(netiputil.AddrString(addr))
}

func init() {
	yaml.RegisterCustomUnmarshaler(unmarshalAddr)
	yaml.RegisterCustomUnmarshaler(unmarshalAddrPort)
	yaml.RegisterCustomMarshaler(marshalAddr)
	yaml.RegisterCustomMarshaler(marshalAddrPort)
}
