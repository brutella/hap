//go:build !linux

package bridgekit

// ApplyTCPSockOpts is a no-op off Linux; Go keepalive still applies.
func ApplyTCPSockOpts(fd int) error { return nil }
