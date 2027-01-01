package server

import (
	"crypto/tls"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"
)

// certSource serves the TLS certificate and notices when the files are
// replaced: certificates are renewed while the server runs, for example
// by the Home Assistant Let's Encrypt add-on, and without this the server
// would serve the old one until it is restarted and finally expires.
type certSource struct {
	certFile, keyFile string

	mu     sync.Mutex
	cert   *tls.Certificate
	stamps [2]fileStamp
}

// fileStamp is what a replaced file changes; the zero value matches no
// file, so a file that cannot be stat'ed is read again next time.
type fileStamp struct {
	size    int64
	modTime time.Time
}

func stampOf(name string) fileStamp {
	info, err := os.Stat(name)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{size: info.Size(), modTime: info.ModTime()}
}

// newCertSource loads the key pair, so that unreadable files stop the
// server at startup instead of failing the first handshake.
func newCertSource(certFile, keyFile string) (*certSource, error) {
	s := &certSource{certFile: certFile, keyFile: keyFile}
	if err := s.reload(); err != nil {
		return nil, err
	}
	return s, nil
}

// reload reads the key pair and remembers what the files looked like
// before it read them: a file replaced while loading is then picked up by
// the next handshake rather than missed.
func (s *certSource) reload() error {
	stamps := [2]fileStamp{stampOf(s.certFile), stampOf(s.keyFile)}
	cert, err := tls.LoadX509KeyPair(s.certFile, s.keyFile)
	if err != nil {
		return fmt.Errorf("load TLS certificate %s and key %s: %w", s.certFile, s.keyFile, err)
	}
	s.cert, s.stamps = &cert, stamps
	return nil
}

// GetCertificate implements tls.Config.GetCertificate. A pair that cannot
// be loaded leaves the previous one in place: during a renewal the two
// files change one after another, and the old certificate is still valid.
func (s *certSource) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stamps == [2]fileStamp{stampOf(s.certFile), stampOf(s.keyFile)} {
		return s.cert, nil
	}
	if err := s.reload(); err != nil {
		slog.Warn("keeping the previous TLS certificate", "error", err.Error())
		return s.cert, nil
	}
	attrs := []any{"certfile", s.certFile}
	if s.cert.Leaf != nil {
		attrs = append(attrs, "expires", s.cert.Leaf.NotAfter.UTC().Format(time.RFC3339))
	}
	slog.Info("TLS certificate reloaded", attrs...)
	return s.cert, nil
}
