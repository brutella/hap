package bridgekit

import (
	"net"
	"net/http"
	"testing"
	"time"
)

func TestBackoffCapsAndJitters(t *testing.T) {
	for attempt := 1; attempt < 20; attempt++ {
		d := Backoff(attempt, time.Second, 30*time.Second)
		if d <= 0 || d > 36*time.Second {
			t.Fatalf("attempt %d backoff %s out of bounds", attempt, d)
		}
	}
	if d := Backoff(1, time.Second, 30*time.Second); d < 800*time.Millisecond || d > 1200*time.Millisecond {
		t.Fatalf("first backoff %s, want ~1s jittered", d)
	}
}

func TestHTTPTransportBounds(t *testing.T) {
	tr := HTTPTransport()
	if tr.ResponseHeaderTimeout != 8*time.Second || tr.IdleConnTimeout != 30*time.Second {
		t.Fatalf("transport timeouts not bounded: %+v", tr)
	}
	if tr.ForceAttemptHTTP2 {
		t.Fatal("HTTP/2 must stay off so one wedged connection cannot multiplex all requests")
	}
	if tr.DialContext == nil {
		t.Fatal("resilient dialer not wired")
	}
}

func TestResilientDialerDialsAndAppliesOpts(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err == nil {
			ApplyToConn(c)
			c.Close()
		}
	}()
	conn, err := ResilientDialer(2*time.Second).Dial("tcp4", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	var _ *http.Client = HTTPClient(time.Second)
}
