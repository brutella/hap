package bridgekit

import "syscall"

// ApplyTCPSockOpts sets dead-peer detection on a TCP socket fd:
// keepalive probes after 15s idle, every 5s, 3 misses closes; and
// TCP_USER_TIMEOUT so unacked data on a blackholed connection fails
// in 15s instead of exponential retransmit backoff for minutes.
func ApplyTCPSockOpts(fd int) error {
	opts := []struct{ level, name, val int }{
		{syscall.SOL_SOCKET, syscall.SO_KEEPALIVE, 1},
		{syscall.IPPROTO_TCP, syscall.TCP_KEEPIDLE, 15},
		{syscall.IPPROTO_TCP, syscall.TCP_KEEPINTVL, 5},
		{syscall.IPPROTO_TCP, syscall.TCP_KEEPCNT, 3},
		{syscall.IPPROTO_TCP, 18 /* TCP_USER_TIMEOUT */, 15000},
		{syscall.IPPROTO_TCP, syscall.TCP_NODELAY, 1},
	}
	var firstErr error
	for _, o := range opts {
		if err := syscall.SetsockoptInt(fd, o.level, o.name, o.val); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
