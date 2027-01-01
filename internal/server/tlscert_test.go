package server

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/treestack/homeddns/internal/logging"
	"github.com/treestack/homeddns/internal/provider/providertest"
)

// writeKeyPair writes a self-signed certificate with the given serial
// number and its key, so a test can tell two generations apart.
func writeKeyPair(t *testing.T, certFile, keyFile string, serial int64) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
}

// touch moves the modification time forward: two writes in one test can
// otherwise land in the same timestamp, which no renewal ever does.
func touch(t *testing.T, names ...string) {
	t.Helper()
	later := time.Now().Add(time.Minute)
	for _, name := range names {
		if err := os.Chtimes(name, later, later); err != nil {
			t.Fatal(err)
		}
	}
}

// serial returns the serial number of the certificate the source serves.
func serial(t *testing.T, s *certSource) int64 {
	t.Helper()
	cert, err := s.GetCertificate(nil)
	if err != nil {
		t.Fatalf("GetCertificate: %v", err)
	}
	leaf := cert.Leaf
	if leaf == nil {
		if leaf, err = x509.ParseCertificate(cert.Certificate[0]); err != nil {
			t.Fatal(err)
		}
	}
	return leaf.SerialNumber.Int64()
}

func newPair(t *testing.T) (certFile, keyFile string) {
	t.Helper()
	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "fullchain.pem"), filepath.Join(dir, "privkey.pem")
	writeKeyPair(t, certFile, keyFile, 1)
	return certFile, keyFile
}

func TestCertSourceRefusesUnreadableFiles(t *testing.T) {
	dir := t.TempDir()
	_, err := newCertSource(filepath.Join(dir, "missing.pem"), filepath.Join(dir, "key.pem"))
	if err == nil {
		t.Fatal("newCertSource succeeded without files")
	}
	if !strings.Contains(err.Error(), "missing.pem") {
		t.Errorf("error %q does not name the certificate file", err)
	}
}

func TestCertSourceRefusesMismatchedPair(t *testing.T) {
	certFile, keyFile := newPair(t)
	_, otherKey := newPair(t)
	if _, err := newCertSource(certFile, otherKey); err == nil {
		t.Fatal("newCertSource accepted a key that does not match the certificate")
	}
	if _, err := newCertSource(certFile, keyFile); err != nil {
		t.Fatalf("matching pair rejected: %v", err)
	}
}

func TestCertSourceKeepsUnchangedFiles(t *testing.T) {
	source, err := newCertSource(newPair(t))
	if err != nil {
		t.Fatal(err)
	}
	first, _ := source.GetCertificate(nil)
	second, _ := source.GetCertificate(nil)
	if first != second {
		t.Error("certificate reloaded although the files did not change")
	}
}

func TestCertSourceServesRenewedPair(t *testing.T) {
	quietLogs(t)
	certFile, keyFile := newPair(t)
	source, err := newCertSource(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := serial(t, source); got != 1 {
		t.Fatalf("serial = %d, want 1", got)
	}

	writeKeyPair(t, certFile, keyFile, 2)
	touch(t, certFile, keyFile)
	if got := serial(t, source); got != 2 {
		t.Errorf("serial = %d after the renewal, want 2", got)
	}
}

func TestCertSourceKeepsLastGoodPairOnBrokenReplacement(t *testing.T) {
	var logs bytes.Buffer
	logging.Init(&logs)
	t.Cleanup(func() { logging.Init(os.Stderr) })

	certFile, keyFile := newPair(t)
	source, err := newCertSource(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}

	// Renewal writes the two files one after another: a handshake in
	// between sees a certificate that does not match the key.
	writeKeyPair(t, certFile, filepath.Join(t.TempDir(), "unused.pem"), 2)
	touch(t, certFile)

	if got := serial(t, source); got != 1 {
		t.Errorf("serial = %d, want the previous certificate 1", got)
	}
	if !strings.Contains(logs.String(), "keeping the previous TLS certificate") || !strings.Contains(logs.String(), filepath.Base(certFile)) {
		t.Errorf("no warning naming the file:\n%s", logs.String())
	}

	// Once the key arrives, the renewed pair is served.
	writeKeyPair(t, certFile, keyFile, 3)
	touch(t, certFile, keyFile)
	if got := serial(t, source); got != 3 {
		t.Errorf("serial = %d after the complete renewal, want 3", got)
	}
}

// servedSerial opens a fresh connection and returns the serial number of
// the certificate the server presents.
func servedSerial(t *testing.T, port int) int64 {
	t.Helper()
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	resp, err := (&http.Client{Transport: transport}).Get(fmt.Sprintf("https://127.0.0.1:%d/health", port))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.TLS == nil || len(resp.TLS.PeerCertificates) == 0 {
		t.Fatal("no peer certificate")
	}
	return resp.TLS.PeerCertificates[0].SerialNumber.Int64()
}

func TestRunServesRenewedCertificate(t *testing.T) {
	quietLogs(t)
	certFile, keyFile := writeSelfSigned(t)
	config := testConfig(providertest.NewFake(), "")
	config.Port = freePort(t)
	config.TLS, config.CertFile, config.KeyFile = true, certFile, keyFile

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go Run(ctx, config)

	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	waitFor(t, func() bool {
		resp, err := (&http.Client{Transport: transport}).Get(fmt.Sprintf("https://127.0.0.1:%d/health", config.Port))
		if err != nil {
			return false
		}
		resp.Body.Close()
		return true
	})
	if got := servedSerial(t, config.Port); got != 1 {
		t.Fatalf("serial = %d, want the certificate the server started with", got)
	}

	// The Let's Encrypt add-on renews the files in place.
	writeKeyPair(t, certFile, keyFile, 42)
	touch(t, certFile, keyFile)

	if got := servedSerial(t, config.Port); got != 42 {
		t.Errorf("serial = %d after the renewal, want 42; the server did not reload", got)
	}
}

func TestRunRefusesToStartWithoutACertificate(t *testing.T) {
	quietLogs(t)
	fake := providertest.NewFake()
	config := testConfig(fake, "")
	config.Port = freePort(t)
	config.TLS = true
	config.CertFile, config.KeyFile = filepath.Join(t.TempDir(), "missing.pem"), filepath.Join(t.TempDir(), "key.pem")

	err := Run(context.Background(), config)
	if err == nil {
		t.Fatal("Run served with an unreadable certificate")
	}
	if !strings.Contains(err.Error(), "missing.pem") {
		t.Errorf("error %q does not name the certificate file", err)
	}
	if !fake.Closed() {
		t.Error("provider not closed after the failed start")
	}
}
