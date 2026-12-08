package api

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"os"
)

// newTransport returns the transport every Capigo HTTP client uses.
//
// On macOS and Windows, Go verifies certificates through the OS and never reads
// SSL_CERT_FILE. Sandboxed agent shells that intercept TLS hand their per-session
// CA to tools only through that variable, so without this the CLI fails with
// "certificate is not trusted" where curl succeeds. The extra certs are added on
// top of the system pool, so normal trust is unchanged.
func newTransport() http.RoundTripper {
	pool := certPoolFromEnv()
	if pool == nil {
		return http.DefaultTransport
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.TLSClientConfig = &tls.Config{RootCAs: pool}
	return t
}

// certPoolFromEnv returns the system pool plus the certs in SSL_CERT_FILE, or
// nil when the variable is unset or names no readable PEM certificate. A bad
// file then fails the same TLS check it fails today, so nothing is hidden.
func certPoolFromEnv() *x509.CertPool {
	path := os.Getenv("SSL_CERT_FILE")
	if path == "" {
		return nil
	}
	pem, err := os.ReadFile(path) //nolint:gosec // the user names this file, as for curl and openssl
	if err != nil {
		return nil
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil
	}
	return pool
}
