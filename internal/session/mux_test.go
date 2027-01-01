package session

import (
	"io"
	"net"
	"testing"
	"time"
)

func TestSharedSocketPreservesBothProtocols(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	signal := make(chan net.Conn, 1)
	g := newGateway(l, func(c net.Conn) bool { signal <- c; return true })
	defer g.Close()
	send := func(msg string) {
		c, e := net.DialTimeout("tcp4", l.Addr().String(), time.Second)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { c.Close() })
		if msg != "" {
			io.WriteString(c, msg[:1])
			io.WriteString(c, msg[1:])
		}
	}
	send("")
	raw := "\x16\x03\x01\x00\x05hello"
	http := "GET /app HTTP/1.1\r\n\r\n"
	send(raw)
	send(http)
	for _, entry := range []struct {
		msg  string
		from chan net.Conn
	}{{raw, signal}, {http, g.http}} {
		select {
		case c := <-entry.from:
			c.SetDeadline(time.Now().Add(time.Second))
			b := make([]byte, len(entry.msg))
			_, e = io.ReadFull(c, b)
			c.Close()
			if e != nil || string(b) != entry.msg {
				t.Fatal("分流造成首包丢失")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("预连接阻塞了应用入口")
		}
	}
}
