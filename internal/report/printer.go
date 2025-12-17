package report

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"certcheck/internal/input"
	"certcheck/internal/verify"
)

func Print(t input.Target, state tls.ConnectionState, r verify.Result) {

	fmt.Println("=== Input ===")
	fmt.Println("Host:", t.Host)
	fmt.Println("Port:", t.Port)
	fmt.Println("Time:", time.Now().Format(time.RFC3339))
	fmt.Println()

	fmt.Println("=== TLS Handshake ===")
	fmt.Println("TLS Version:", tlsVersionName(state.Version))
	fmt.Println("Cipher Suite:", cipherSuiteName(state.CipherSuite))
	fmt.Println("Peer Certificates:", len(state.PeerCertificates))
	fmt.Println()

	fmt.Println("=== Peer Certificate(s) Sent By Server ===")
	for i, c := range state.PeerCertificates {
		fmt.Printf("\n--- Certificate #%d ---\n", i)
		printCert(c)
	}

	fmt.Println()
	fmt.Println("=== Verification (Chain + Hostname + Time + Trust) ===")
	if r.Error != nil {
		fmt.Println("Result: FAILED")
		fmt.Println("Reason:", r.Error)
		return
	}

	fmt.Println("Result: PASSED")
	fmt.Println("Verified chain(s):", len(r.Chains))

	for i, chain := range r.Chains {
		fmt.Printf("\nChain %d:\n", i+1)
		for j, c := range chain {
			role := "Intermediate"
			if j == 0 {
				role = "Server"
			} else if j == len(chain)-1 {
				role = "Root/Anchor"
			}
			fmt.Printf("  %s: %s\n", role, c.Subject)
		}
	}
}

func printCert(c *x509.Certificate) {
	fmt.Println("Subject   :", oneLine(c.Subject.String()))
	fmt.Println("Issuer    :", oneLine(c.Issuer.String()))
	fmt.Println("Serial    :", c.SerialNumber)
	fmt.Println("NotBefore :", c.NotBefore.Format(time.RFC3339))
	fmt.Println("NotAfter  :", c.NotAfter.Format(time.RFC3339))
	fmt.Println("SigAlg    :", c.SignatureAlgorithm)
	fmt.Println("PubKeyAlg :", c.PublicKeyAlgorithm)
	fmt.Println("Fingerprint(SHA-256):", sha256FP(c.Raw))

	if len(c.DNSNames) > 0 {
		fmt.Println("DNS SANs  :", strings.Join(c.DNSNames, ", "))
	} else {
		fmt.Println("DNS SANs  : (none)")
	}

	fmt.Println("IsCA      :", c.IsCA)
	fmt.Println("KeyUsage  :", keyUsageString(c.KeyUsage))
	fmt.Println("ExtKeyUsage:", extKeyUsageString(c.ExtKeyUsage))
}

func sha256FP(b []byte) string {
	sum := sha256.Sum256(b)
	h := strings.ToUpper(hex.EncodeToString(sum[:]))
	var out []string
	for i := 0; i < len(h); i += 2 {
		out = append(out, h[i:i+2])
	}
	return strings.Join(out, ":")
}
