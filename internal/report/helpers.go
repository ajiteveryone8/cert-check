package report

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"strings"
)

func tlsVersionName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS10:
		return "TLS 1.0"
	default:
		return fmt.Sprintf("0x%X", v)
	}
}

func cipherSuiteName(id uint16) string {
	for _, cs := range tls.CipherSuites() {
		if cs.ID == id {
			return cs.Name
		}
	}
	for _, cs := range tls.InsecureCipherSuites() {
		if cs.ID == id {
			return cs.Name + " (insecure)"
		}
	}
	return fmt.Sprintf("0x%X", id)
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func keyUsageString(ku x509.KeyUsage) string {
	if ku == 0 {
		return "(none)"
	}
	var parts []string
	if ku&x509.KeyUsageDigitalSignature != 0 {
		parts = append(parts, "DigitalSignature")
	}
	if ku&x509.KeyUsageKeyEncipherment != 0 {
		parts = append(parts, "KeyEncipherment")
	}
	if ku&x509.KeyUsageCertSign != 0 {
		parts = append(parts, "CertSign")
	}
	if ku&x509.KeyUsageCRLSign != 0 {
		parts = append(parts, "CRLSign")
	}
	if ku&x509.KeyUsageKeyAgreement != 0 {
		parts = append(parts, "KeyAgreement")
	}
	if ku&x509.KeyUsageContentCommitment != 0 {
		parts = append(parts, "ContentCommitment")
	}
	if ku&x509.KeyUsageDataEncipherment != 0 {
		parts = append(parts, "DataEncipherment")
	}
	return strings.Join(parts, " | ")
}

func extKeyUsageString(ekus []x509.ExtKeyUsage) string {
	if len(ekus) == 0 {
		return "(none)"
	}
	var parts []string
	for _, eku := range ekus {
		switch eku {
		case x509.ExtKeyUsageServerAuth:
			parts = append(parts, "ServerAuth")
		case x509.ExtKeyUsageClientAuth:
			parts = append(parts, "ClientAuth")
		case x509.ExtKeyUsageCodeSigning:
			parts = append(parts, "CodeSigning")
		case x509.ExtKeyUsageEmailProtection:
			parts = append(parts, "EmailProtection")
		case x509.ExtKeyUsageTimeStamping:
			parts = append(parts, "TimeStamping")
		case x509.ExtKeyUsageOCSPSigning:
			parts = append(parts, "OCSPSigning")
		default:
			parts = append(parts, fmt.Sprintf("ExtKeyUsage(%d)", int(eku)))
		}
	}
	return strings.Join(parts, " | ")
}
