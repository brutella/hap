package bridgekit

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"net"
	"net/http"
	"syscall"
	"time"
)

// Backoff returns exponential backoff with jitter: base, 2*base, ...
// capped at max. attempt starts at 1. Jitter spreads reconnects so
// bridges do not hammer a recovering network/device in lockstep.
func Backoff(attempt int, base, max time.Duration) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := base
	for i := 1; i < attempt && d < max; i++ {
		d *= 2
	}
	if d > max {
		d = max
	}
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return d
	}
	// 0.8x .. 1.2x
	span := 0.4 * (float64(binary.BigEndian.Uint16(b[:])) / 65535.0)
	return time.Duration(float64(d) * (0.8 + span))
}

// ResilientDialer returns a dialer whose TCP connections detect a
// silently dropped peer (device sleep, IP change, NAT/firewall state
// expiry, blackholed route) in seconds instead of retransmitting for
// minutes: keepalive probes plus TCP_USER_TIMEOUT on Linux.
func ResilientDialer(timeout time.Duration) *net.Dialer {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &net.Dialer{
		Timeout: timeout,
		Control: func(_, _ string, c syscall.RawConn) error {
			var sockErr error
			err := c.Control(func(fd uintptr) {
				sockErr = ApplyTCPSockOpts(int(fd))
			})
			if err != nil {
				return err
			}
			return sockErr
		},
	}
}

// ApplyToConn applies the same dead-peer detection to an accepted
// connection (e.g. a HomeKit hub session whose hub slept or moved).
func ApplyToConn(conn net.Conn) {
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.SetNoDelay(true)
		_ = tcp.SetKeepAlive(true)
		_ = tcp.SetKeepAlivePeriod(15 * time.Second)
		if raw, err := tcp.SyscallConn(); err == nil {
			_ = raw.Control(func(fd uintptr) { _ = ApplyTCPSockOpts(int(fd)) })
		}
	}
}

// HTTPTransport is a transport that cannot wedge on one pooled
// connection: HTTP/1.1 only (no single HTTP/2 connection multiplexing
// every request into a blackhole), bounded header wait, short idle
// lifetime so stale pooled connections are discarded and redialed,
// and a resilient dialer for dead-peer detection.
func HTTPTransport() *http.Transport {
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           ResilientDialer(5 * time.Second).DialContext,
		ForceAttemptHTTP2:     false,
		TLSNextProto:          map[string]func(string, *tls.Conn) http.RoundTripper{},
		MaxIdleConnsPerHost:   2,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 8 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
}

// HTTPClient returns a client on HTTPTransport with an overall timeout.
// A zero timeout leaves per-request context deadlines in charge (SSE).
func HTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: HTTPTransport(), Timeout: timeout}
}
