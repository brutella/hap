package hap

import (
	"net"
	"time"
)

type listener struct {
	*net.TCPListener
}

func (ln *listener) Accept() (con net.Conn, err error) {
	con, err = ln.AcceptTCP()
	if err != nil {
		return
	}

	// TCP keepalive so stale hub sessions die instead of
	// stalling the first tile open after idle.
	if tcpconn, ok := con.(*net.TCPConn); ok {
		tcpconn.SetKeepAlive(true)
		tcpconn.SetKeepAlivePeriod(30 * time.Second)
		tcpconn.SetNoDelay(true)
	}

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
