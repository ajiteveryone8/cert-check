package input

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

type Target struct {
	Host string
	Port string
}

func Parse(args []string) (Target, error) {
	if len(args) < 2 {
		return Target{}, errors.New("missing target")
	}

	host, port := extract(args[1])
	if host == "" {
		return Target{}, errors.New("invalid host")
	}
	if port == "" {
		port = "443"
	}

	return Target{Host: host, Port: port}, nil
}

func extract(s string) (string, string) {
	s = strings.TrimSpace(s)

	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		u, err := url.Parse(s)
		if err != nil {
			return "", ""
		}
		return u.Hostname(), u.Port()
	}

	if i := strings.Index(s, "/"); i >= 0 {
		s = s[:i]
	}

	if h, p, err := net.SplitHostPort(s); err == nil {
		return h, p
	}

	return s, ""
}
