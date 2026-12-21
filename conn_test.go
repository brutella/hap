package hap

import (
	"net"
	"testing"
	"time"
)

func TestEnqueueEventNeverBlocksOnDeadHub(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	c := newConn(server)
	start := time.Now()
	for i := 0; i < 200; i++ {
		c.enqueueEvent([]byte("event"))
	}
	if time.Since(start) > time.Second {
		t.Fatal("enqueue blocked on dead hub")
	}
}
