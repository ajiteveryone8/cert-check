package tlsconn

import (
	"crypto/tls"
	"net"
	"time"

	"certcheck/internal/input"
)

func Dial(t input.Target) (tls.ConnectionState, error) {
	dialer := &net.Dialer{Timeout: 8 * time.Second}

	conn, err := tls.DialWithDialer(
		dialer,
		"tcp",
		net.JoinHostPort(t.Host, t.Port),
		&tls.Config{
			ServerName: t.Host,
			MinVersion: tls.VersionTLS12,
		},
	)
	if err != nil {
		return tls.ConnectionState{}, err
	}
	defer conn.Close()

	return conn.ConnectionState(), nil
}
