package api

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// tlsServerWithCAFile starts a TLS server and writes its certificate to a PEM
// file, standing in for the per-session CA a TLS-intercepting proxy hands out.
func tlsServerWithCAFile(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "proxy_cert.pem")
	block := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(path, block, 0o600); err != nil {
		t.Fatal(err)
	}
	return srv, path
}

func getWith(t *testing.T, rt http.RoundTripper, url string) error {
	t.Helper()
	resp, err := (&http.Client{Transport: rt}).Get(url)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}

func TestNewTransport_TrustsSSLCertFile(t *testing.T) {
	srv, path := tlsServerWithCAFile(t)
	t.Setenv("SSL_CERT_FILE", path)

	if err := getWith(t, newTransport(), srv.URL); err != nil {
		t.Fatalf("request with SSL_CERT_FILE set: %v", err)
	}
}

func TestNewTransport_KeepsProxyFromEnvironment(t *testing.T) {
	_, path := tlsServerWithCAFile(t)
	t.Setenv("SSL_CERT_FILE", path)

	rt := newTransport()
	tr, ok := rt.(*http.Transport)
	if !ok || rt == http.DefaultTransport {
		t.Fatalf("want a cloned *http.Transport, got %T", rt)
	}
	if tr.Proxy == nil {
		t.Fatal("cloned transport dropped the environment proxy")
	}
}

func TestNewTransport_WithoutSSLCertFileRejectsUnknownCA(t *testing.T) {
	srv, _ := tlsServerWithCAFile(t)
	t.Setenv("SSL_CERT_FILE", "")

	if newTransport() != http.DefaultTransport {
		t.Fatal("unset SSL_CERT_FILE should keep the default transport")
	}
	if err := getWith(t, newTransport(), srv.URL); err == nil {
		t.Fatal("want a TLS error for a CA the system does not trust")
	}
}

func TestNewTransport_BadSSLCertFileFallsBack(t *testing.T) {
	notPEM := filepath.Join(t.TempDir(), "not.pem")
	if err := os.WriteFile(notPEM, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"missing file": filepath.Join(t.TempDir(), "missing.pem"),
		"no certs":     notPEM,
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SSL_CERT_FILE", path)
			if newTransport() != http.DefaultTransport {
				t.Fatal("want the default transport")
			}
		})
	}
}

// Guards the wiring: the API client itself, not just newTransport, must trust
// SSL_CERT_FILE, or #173 comes back the moment the client is rebuilt.
func TestNewClient_TrustsSSLCertFile(t *testing.T) {
	srv, path := tlsServerWithCAFile(t)
	t.Setenv("SSL_CERT_FILE", path)

	c, err := NewClient(srv.URL, "csk_testkey123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Do(context.Background(), http.MethodGet, "/health", nil, nil); err != nil {
		t.Fatalf("API client request with SSL_CERT_FILE set: %v", err)
	}
}
