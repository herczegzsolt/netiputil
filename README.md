# netiputil

A tiny Go utility package for a more relaxed representation of `netip.AddrPort` and `netip.Addr` datatypes.
[Documentation](https://pkg.go.dev/github.com/herczegzsolt/netiputil)

## Features

This library is an easy wrapper to parse IP addresses from configurations or
other sources, where more relaxed formats may occur. Key differences from the
standard library `netip` parsers are:

- Empty strings are treated as zero values
- Bracketed IPv6 addresses for `netip.Addr` are accepted
- Omits port numbers for `netip.AddrPort` when `.Port() == 0`
- Omits address for `netip.AddrPort` when `.Addr() == netip.Addr{}`

## Usage

```go
import "github.com/herczegzsolt/netiputil"

// Parse flexible address formats
addr, _ := netiputil.StringAddr("")              // netip.Addr{}
addr, _ := netiputil.StringAddr("[2001:db8::1]") // netip.MustParseAddr("2001:db8::1")

// Parse flexible address:port formats
addrPort, _ := netiputil.StringAddrPort(":8080")           // netip.AddrPortFrom(netip.Addr{}, 8080)
addrPort, _ := netiputil.StringAddrPort("192.0.2.1")       // netip.MustParseAddrPort("192.0.2.1:0")
addrPort, _ := netiputil.StringAddrPort("192.0.2.1:8080")  // netip.MustParseAddrPort("192.0.2.1:8080")

// Format with relaxed output (empty strings for zero values)
s := netiputil.AddrString(netip.Addr{})     // ""
s := netiputil.AddrPortString(netip.MustParseAddrPort("[2001:db8::1]:0"))     // 2001:db8::1
s := netiputil.PortString(0)                // ""
```
