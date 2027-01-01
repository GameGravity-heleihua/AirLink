package session

import (
	"bufio"
	"net"
	"sync"
	"time"
)

// 安装页与加密的 APK 流共用一个局域网入口。浏览器空闲预连接不能阻塞扫码。
type gateway struct {
	base  net.Listener
	http  chan net.Conn
	done  chan struct{}
	slots chan struct{}
	close sync.Once
	onTLS func(net.Conn) bool
}

func newGateway(l net.Listener, handler func(net.Conn) bool) *gateway {
	g := &gateway{base: l, http: make(chan net.Conn), done: make(chan struct{}), slots: make(chan struct{}, 24), onTLS: handler}
	go g.loop()
	return g
}
func (g *gateway) Addr() net.Addr { return g.base.Addr() }
func (g *gateway) Accept() (net.Conn, error) {
	select {
	case <-g.done:
		return nil, net.ErrClosed
	case c := <-g.http:
		return c, nil
	}
}
func (g *gateway) Close() error {
	g.close.Do(func() { close(g.done); g.base.Close() })
	return nil
}

type replay struct {
	net.Conn
	src *bufio.Reader
}

func (r *replay) Read(b []byte) (int, error) { return r.src.Read(b) }
func (g *gateway) loop() {
	defer g.Close()
	for {
		c, err := g.base.Accept()
		if err != nil {
			return
		}
		select {
		case g.slots <- struct{}{}:
			go g.forward(c)
		default:
			c.Close()
		}
	}
}
func (g *gateway) forward(c net.Conn) {
	defer func() { <-g.slots }()
	handed := false
	defer func() {
		if !handed {
			c.Close()
		}
	}()
	r := bufio.NewReaderSize(c, 1024)
	c.SetReadDeadline(time.Now().Add(4 * time.Second))
	b, e := r.Peek(4)
	if e != nil {
		return
	}
	c.SetReadDeadline(time.Time{})
	conn := &replay{c, r}
	if b[0] == 0x16 && b[1] == 3 {
		handed = g.onTLS(conn)
		return
	}
	switch string(b) {
	case "GET ", "POST", "HEAD", "OPTI":
		select {
		case g.http <- conn:
			handed = true
		case <-g.done:
		case <-time.After(4 * time.Second):
		}
	}
}
