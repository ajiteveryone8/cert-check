package verify

import (
	"crypto/x509"
	"errors"
	"time"

	"certcheck/internal/input"
)

type Result struct {
	Chains [][]*x509.Certificate
	Error  error
}

func Run(t input.Target, peerCerts []*x509.Certificate) Result {
	if len(peerCerts) == 0 {
		return Result{Error: errors.New("no peer certificates to verify")}
	}

	leaf := peerCerts[0]

	intermediates := x509.NewCertPool()
	for _, c := range peerCerts[1:] {
		intermediates.AddCert(c)
	}

	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil {
		return Result{Error: errors.New("failed to load system root certificates")}
	}

	chains, err := leaf.Verify(x509.VerifyOptions{
		DNSName:       t.Host,
		Intermediates: intermediates,
		Roots:         roots,
		CurrentTime:   time.Now(),
	})

	return Result{Chains: chains, Error: err}
}
