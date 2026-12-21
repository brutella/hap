package hap

import (
	"net"
	"testing"

	"github.com/brutella/dnssd"
	"github.com/brutella/hap/accessory"
	"github.com/brutella/hap/service"
)

// The mDNS service for an IPv4-pinned server must advertise A only:
// dnssd answers contain no AAAA records for iOS to stall on.
func TestServiceAdvertisesIPv4Only(t *testing.T) {
	a := accessory.New(accessory.Info{Name: "Fan"}, accessory.TypeFan)
	a.AddS(service.NewFan().S)
	s, err := NewServer(NewMemStore(), a)
	if err != nil {
		t.Fatal(err)
	}
	s.Addr = "192.168.4.20:51827"
	s.port = 51827
	s.Ifaces = []string{"enp1s0f0"}

	svc, err := s.service()
	if err != nil {
		t.Fatal(err)
	}
	if len(svc.IPs) != 1 || !svc.IPs[0].Equal(net.ParseIP("192.168.4.20")) {
		t.Fatalf("advertised IPs = %v, want [192.168.4.20]", svc.IPs)
	}
	iface := &net.Interface{Name: "enp1s0f0"}
	if aaaa := dnssd.AAAA(svc, iface); len(aaaa) != 0 {
		t.Fatalf("AAAA records = %v, want none", aaaa)
	}
	as := dnssd.A(svc, iface)
	if len(as) != 1 || !as[0].A.Equal(net.ParseIP("192.168.4.20")) {
		t.Fatalf("A records = %v, want [192.168.4.20]", as)
	}
}

func TestAdvertisedIPv4sFiltersLinkLocalAndV6(t *testing.T) {
	s := &Server{Addr: "169.254.1.2:51827"}
	// Link-local listen addr falls through to interface scan; result
	// must never contain link-local or IPv6 addresses.
	for _, ip := range s.advertisedIPv4s() {
		if ip.To4() == nil || ip.IsLinkLocalUnicast() {
			t.Fatalf("advertised %v is not a routable IPv4", ip)
		}
	}
	s = &Server{Addr: "[fe80::1]:51827"}
	for _, ip := range s.advertisedIPv4s() {
		if ip.To4() == nil {
			t.Fatalf("advertised %v is IPv6", ip)
		}
	}
}
