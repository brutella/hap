package hap

import "net"

// advertisedIPv4s returns the IPv4 addresses to publish in mDNS for this
// server: exactly the pinned listen address when Addr names one, otherwise
// the non-link-local IPv4 addresses of the configured interfaces (or all
// up multicast interfaces). IPv6 and link-local addresses are never
// advertised, so dnssd answers contain A records only, no AAAA.
func (s *Server) advertisedIPv4s() []net.IP {
	if host, _, err := net.SplitHostPort(s.Addr); err == nil {
		if ip := net.ParseIP(host); ip != nil {
			if v4 := ip.To4(); v4 != nil && !v4.IsUnspecified() && !v4.IsLinkLocalUnicast() {
				return []net.IP{v4}
			}
		}
	}
	var ifaces []net.Interface
	if len(s.Ifaces) > 0 {
		for _, name := range s.Ifaces {
			if ifi, err := net.InterfaceByName(name); err == nil {
				ifaces = append(ifaces, *ifi)
			}
		}
	} else if all, err := net.Interfaces(); err == nil {
		for _, ifi := range all {
			if ifi.Flags&net.FlagUp != 0 && ifi.Flags&net.FlagMulticast != 0 && ifi.Flags&net.FlagLoopback == 0 {
				ifaces = append(ifaces, ifi)
			}
		}
	}
	var ips []net.IP
	seen := map[string]bool{}
	for _, ifi := range ifaces {
		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip, _, err := net.ParseCIDR(addr.String())
			if err != nil {
				continue
			}
			v4 := ip.To4()
			if v4 == nil || v4.IsLinkLocalUnicast() || v4.IsLoopback() || v4.IsUnspecified() {
				continue
			}
			if !seen[v4.String()] {
				seen[v4.String()] = true
				ips = append(ips, v4)
			}
		}
	}
	return ips
}
