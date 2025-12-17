# cert-check — TLS Certificate Validation Tool (Go)

`cert-check` is a Go-based TLS certificate validation utility that verifies HTTPS
server certificates the same way a modern browser does, using the operating
system’s trusted Root CA store.

It is designed for security inspection, diagnostics, compliance checks, and
backend or device-side HTTPS validation on Windows.

---

## Features

* Accepts hostname or full URL
* Performs real TLS handshake
* Builds certificate chain using OS Root CA store
* Validates:
  * Certificate trust chain
  * Hostname / SAN matching
  * Expiry / validity period
* Prints full certificate chain:
  * Server (leaf)
  * Intermediate CA(s)
  * Root CA (trust anchor)
* No hard-coded domains
* Works on Windows (single `.exe` output)

---

## Prerequisites

* Windows 10 / 11
* Go 1.22 or later

### Install Go

Download and install Go from:

https://go.dev/dl/




Verify installation:

#### Open CMD

```cmd
go version
```

## Project Structure
```
cert-check/
│
├── cmd/
│   └── certcheck/
│       └── main.go          # Entry point (CLI)
│
├── internal/
│   ├── input/               # Argument parsing & host extraction
│   │   └── parser.go
│   │
│   ├── tlsconn/             # TLS connection & handshake
│   │   └── dial.go
│   │
│   ├── verify/              # Certificate chain verification logic
│   │   └── verifier.go
│   │
│   └── report/              # Console output & formatting
│       ├── helpers.go
│       └── printer.go
│
├── go.mod
└── README.md
```
This follows standard Go project layout:

* cmd/ contains executables

* internal/ contains private, security-sensitive logic

## Clone 

```
git clone https://github.com/ajiteveryone8/cert-check
```

## Build the Executable

Open Command Prompt and navigate to the project directory:

```
cd "cert-check"
go build -o certcheck.exe ./cmd/certcheck
```


### This creates:
```
certcheck.exe
```

## Run

Run the tool with a hostname or URL:
```
certcheck.exe <hostname-or-url>
```


## What the Tool Does

* Perform a TLS handshake on port 443

* Retrieve server and intermediate certificates

* Build a trust chain using system Root CAs

* Validate hostname, expiry, and signatures

* Print the verified certificate chain

## Sample Output (Example)
```
=== Input ===
Host: www.example.com
Port: 443
Time: 2025-12-17T17:56:57+05:30

=== TLS Handshake ===
TLS Version: TLS 1.3
Cipher Suite: TLS_AES_128_GCM_SHA256
Peer Certificates: 3

=== Peer Certificate(s) Sent By Server ===

--- Certificate #0 ---
Subject   : CN=www.example.com
Issuer    : CN=WR2,O=Google Trust Services,C=US
Serial    : 184965477381793090646509801846301594948
NotBefore : 2025-11-24T08:41:05Z
NotAfter  : 2026-02-16T08:41:04Z
SigAlg    : SHA256-RSA
PubKeyAlg : ECDSA
Fingerprint(SHA-256): CF:9B:D9:59:20:BB:B8:2F:42:9E:94:CD:4F:3F:EB:85:61:41:5D:9E:24:17:FE:E2:85:05:E4:62:30:A3:E1:21
DNS SANs  : www.example.com
IsCA      : false
KeyUsage  : DigitalSignature
ExtKeyUsage: ServerAuth

--- Certificate #1 ---
Subject   : CN=WR2,O=Google Trust Services,C=US
Issuer    : CN=GTS Root R1,O=Google Trust Services LLC,C=US
Serial    : 170058220837755766831192027518741805976
NotBefore : 2023-12-13T09:00:00Z
NotAfter  : 2029-02-20T14:00:00Z
SigAlg    : SHA256-RSA
PubKeyAlg : RSA
Fingerprint(SHA-256): E6:FE:22:BF:45:E4:F0:D3:B8:5C:59:E0:2C:0F:49:54:18:E1:EB:8D:32:10:F7:88:D4:8C:D5:E1:CB:54:7C:D4
DNS SANs  : (none)
IsCA      : true
KeyUsage  : DigitalSignature | CertSign | CRLSign
ExtKeyUsage: ServerAuth | ClientAuth

--- Certificate #2 ---
Subject   : CN=GTS Root R1,O=Google Trust Services LLC,C=US
Issuer    : CN=GlobalSign Root CA,OU=Root CA,O=GlobalSign nv-sa,C=BE
Serial    : 159159747900478145820483398898491642637
NotBefore : 2020-06-19T00:00:42Z
NotAfter  : 2028-01-28T00:00:42Z
SigAlg    : SHA256-RSA
PubKeyAlg : RSA
Fingerprint(SHA-256): 3E:E0:27:8D:F7:1F:A3:C1:25:C4:CD:48:7F:01:D7:74:69:4E:6F:C5:7E:0C:D9:4C:24:EF:D7:69:13:39:18:E5
DNS SANs  : (none)
IsCA      : true
KeyUsage  : DigitalSignature | CertSign | CRLSign
ExtKeyUsage: (none)

=== Verification (Chain + Hostname + Time + Trust) ===
Result: PASSED
Verified chain(s): 1

Chain 1:
  Server: CN=www.example.com
  Intermediate: CN=WR2,O=Google Trust Services,C=US
  Intermediate: CN=GTS Root R1,O=Google Trust Services LLC,C=US
  Root/Anchor: CN=GlobalSign Root CA,OU=Root CA,O=GlobalSign nv-sa,C=BE
  ```



## How Validation Works (High Level)

* The tool performs the same checks as a browser:

* TLS handshake with Server Name Indication (SNI)

* Certificate signature verification

* Chain building (Server → Intermediate → Root)

* Root trust validation using OS trust store

* Hostname verification using SAN rules

* Expiry check against current system time

* No certificate is trusted unless the operating system trust store allows it.

## Use Cases

* TLS / HTTPS diagnostics

* Certificate chain inspection

## Security Notes

* Uses the operating system’s trusted Root CA store

* Does not bypass trust checks

* No certificate pinning or custom trust unless explicitly added

* Intended for diagnostics and validation, not MITM interception

## License

Internal / educational / tooling use.

Add a license file if distributing publicly.

