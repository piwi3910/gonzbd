package torrentnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"
)

// probeTimeout bounds a health check of the proxy.
const probeTimeout = 3 * time.Second

// ProbeSOCKS5 checks that the proxy answers and accepts our login. It connects and negotiates the
// method (RFC 1928) and the login (RFC 1929) but asks for no connection, so no other host is
// contacted.
func ProbeSOCKS5(ctx context.Context, proxy *url.URL) error {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	addr := net.JoinHostPort(proxy.Hostname(), portOr(proxy.Port(), "1080"))
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return errors.New("cannot connect")
	}
	defer func() { _ = conn.Close() }()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	user := proxy.User.Username()
	pass, _ := proxy.User.Password()
	hello := []byte{5, 1, 0}
	if proxy.User != nil {
		hello = []byte{5, 2, 0, 2}
	}
	if _, err := conn.Write(hello); err != nil {
		return errors.New("no answer to the greeting")
	}
	var rep [2]byte
	if err := readFull(conn, rep[:]); err != nil || rep[0] != 5 {
		return errors.New("it is not a SOCKS5 proxy")
	}
	switch rep[1] {
	case 0:
		return nil
	case 2:
		if proxy.User == nil || len(user) > 255 || len(pass) > 255 {
			return errors.New("it asks for a login")
		}
		msg := append([]byte{1, byte(len(user) & 0xff)}, user...) // both are at most 255 (checked above)
		msg = append(append(msg, byte(len(pass)&0xff)), pass...)
		if _, err := conn.Write(msg); err != nil {
			return errors.New("no answer to the login")
		}
		if err := readFull(conn, rep[:]); err != nil || rep[1] != 0 {
			return errors.New("it refuses the login")
		}
		return nil
	}
	return fmt.Errorf("it accepts no login method we offer")
}

func readFull(c net.Conn, b []byte) error {
	for n := 0; n < len(b); {
		m, err := c.Read(b[n:])
		n += m
		if err != nil && n < len(b) {
			return err
		}
	}
	return nil
}
