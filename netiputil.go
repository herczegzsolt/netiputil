// Package netiputil is a tiny utility package for a more relaxed
// representation of netip.AddrPort and netip.Addr datatypes.
package netiputil

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// AddrString returns the string form of the IP address addr.
// It returns one of 5 forms:
//
//   - "", if addrp is the zero [netip.Addr]
//   - "192.0.2.1"
//   - "2001:db8::1"
//   - "::ffff:192.0.2.1"
//   - "fe80:db8::1%eth0"
//
// Note that unlike the netip package, the zero addr is
// represented as an empty string.
func AddrString(addr netip.Addr) string {
	if !addr.IsValid() {
		return ""
	}
	return addr.String()
}

// AddrPortString returns the string form of the IP address addrp.
// It returns one of 5 forms, if port is zero:
//
//   - "", if addrp is the zero [netip.AddrPort]
//   - ":1337", if addrp.Addr() is the zero [netip.Addr]
//   - "192.0.2.1"
//   - "192.0.2.1:1337"
//   - "2001:db8::1"
//   - "[2001:db8::1]:1337"
//   - "::ffff:192.0.2.1"
//   - "[::ffff:192.0.2.1]:1337"
//   - "fe80:db8::1%eth0"
//   - "[fe80:db8::1%eth0]:1337"
func AddrPortString(addrp netip.AddrPort) string {
	switch {
	case addrp.Port() == 0: // "192.0.2.0" or "2001:0db8::1" or ""
		return AddrString(addrp.Addr())
	case !addrp.Addr().IsValid(): // ":1337"
		return fmt.Sprintf(":%d", addrp.Port())
	default: // "192.0.2.0:1337" or "[2001:0db8::1]:1337"
		return addrp.String()
	}
}

// PortString returns the string form of the port.
// It is either the empty string if the port is zero, or base 10 representation.
func PortString(port uint16) string {
	if port == 0 {
		return ""
	}
	return strconv.Itoa(int(port))
}

// StringAddr parses a string into a netip.Addr.
// It accepts either of the following formats:
//
//   - "", for the zero [netip.Addr]
//   - "192.0.2.1"
//   - "2001:db8::1"
//   - "[2001:db8::1]"
//   - "::ffff:192.0.2.1"
//   - "[::ffff:192.0.2.1]"
//   - "fe80:db8::1%eth0"
//   - "[fe80:db8::1%eth0]"
func StringAddr(s string) (netip.Addr, error) {
	s = strings.TrimSpace(s)
	switch {
	case len(s) == 0: // avoid "unable to parse IP" error
		return netip.Addr{}, nil
	case s[0] == '[' && s[len(s)-1] == ']': // "[2001:db8::1]" or "[192.0.2.0]" (latter errors)
		addr, err := netip.ParseAddr(s[1 : len(s)-1])
		if err != nil {
			return netip.Addr{}, err
		}
		if !addr.Is6() {
			return netip.Addr{}, errors.New("invalid ip " + strconv.Quote(s) + ", square brackets can only be used with IPv6 addresses")
		}
		return addr, nil
	default: // "192.0.2.0" or "2001:db8::1"
		return netip.ParseAddr(s)
	}
}

// StringAddrPort parses a string into a netip.AddrPort.
// It accepts either of the following formats:
//
//   - "", ":" or ":0", for the zero [netip.AddrPort]
//   - ":1337", for the zero [netip.AddrPort] with port 1337
//   - "192.0.2.1"
//   - "192.0.2.1:1337"
//   - "2001:db8::1"
//   - "[2001:db8::1]"
//   - "[2001:db8::1]:1337"
//   - "::ffff:192.0.2.1"
//   - "[::ffff:192.0.2.1]"
//   - "[::ffff:192.0.2.1]:1337"
//   - "fe80:db8::1%eth0"
//   - "[fe80:db8::1%eth0]"
//   - "[fe80:db8::1%eth0]:1337"
func StringAddrPort(s string) (netip.AddrPort, error) {
	s = strings.TrimSpace(s)
	switch {
	case len(s) == 0: // avoid "unable to parse IP" error
		return netip.AddrPortFrom(netip.Addr{}, 0), nil
	case strings.Count(s, ":") != 1 && (s[0] != '[' || s[len(s)-1] == ']'): // "192.0.2.0" or "2001:db8::1" or "[2001:db8::1]"
		addr, err := StringAddr(s)
		return netip.AddrPortFrom(addr, 0), err
	case s[len(s)-1] == ':': // "[2001:db8::1]:" or "127.0.0.1:"
		addr, err := StringAddr(s[:len(s)-1])
		return netip.AddrPortFrom(addr, 0), err
	case s[0] == ':': // ":1337"
		port, err := StringPort(s[1:])
		return netip.AddrPortFrom(netip.Addr{}, port), err
	default: // "192.0.2.0:1337" or "[2001:db8::1]:1337"
		return netip.ParseAddrPort(s)
	}
}

// StringPort parses a string into a uint16 port number.
// It accepts "" or "0" for the zero port, or base 10 representation.
func StringPort(s string) (uint16, error) {
	if s == "" {
		return 0, nil
	}
	port16, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, errors.New("invalid port " + strconv.Quote(s))
	}
	return uint16(port16), nil
}
