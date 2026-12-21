package hap

import (
	"net"

	"github.com/brutella/hap/bridgekit"
)

type listener struct {
	*net.TCPListener
}

func (ln *listener) Accept() (con net.Conn, err error) {
	con, err = ln.AcceptTCP()
	if err != nil {
		return
	}

	// Dead-peer detection (keepalive probes + TCP_USER_TIMEOUT) so a
	// hub that slept, moved IP, or dropped off the network is closed
	// in seconds instead of stalling tile opens on a half-open session.
	bridgekit.ApplyToConn(con)

	conn := newConn(con)
	setConn(conn.RemoteAddr().String(), conn)

	return conn, err
}

func (ln *listener) Close() error {
	return ln.TCPListener.Close()
}

func (ln *listener) Addr() net.Addr {
	return ln.TCPListener.Addr()
}
