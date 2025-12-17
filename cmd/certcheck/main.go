package main

import (
	"fmt"
	"os"

	"certcheck/internal/input"
	"certcheck/internal/report"
	"certcheck/internal/tlsconn"
	"certcheck/internal/verify"
)

func main() {
	target, err := input.Parse(os.Args)
	if err != nil {
		fmt.Println("Error:", err)
		fmt.Println("Usage: certcheck.exe <hostname-or-url>")
		return
	}

	state, err := tlsconn.Dial(target)
	if err != nil {
		fmt.Println("TLS error:", err)
		return
	}

	result := verify.Run(target, state.PeerCertificates)
	report.Print(target, state, result)
}
