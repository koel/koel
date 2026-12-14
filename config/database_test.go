package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/db"
)

type testCertificate struct {
	raw         []byte
	certificate *x509.Certificate
	key         *ecdsa.PrivateKey
}

func issueCertificate(t *testing.T, name string, isCA bool, issuer *testCertificate) testCertificate {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: name},
		DNSNames:              []string{name},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  isCA,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	parent, signer := template, key
	if issuer != nil {
		parent, signer = issuer.certificate, issuer.key
	}

	raw, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}

	certificate, err := x509.ParseCertificate(raw)
	if err != nil {
		t.Fatal(err)
	}

	return testCertificate{raw: raw, certificate: certificate, key: key}
}

func TestTheDatabaseCertificateIsCheckedAgainstKoelsAuthorityOnly(t *testing.T) {
	authority := issueCertificate(t, "Koel CA", true, nil)
	authorities := x509.NewCertPool()
	authorities.AddCert(authority.certificate)

	signedForAnotherHost := issueCertificate(t, "somewhere-else.example", false, &authority)
	selfSigned := issueCertificate(t, "db.example", false, nil)

	if err := verifyChain([][]byte{signedForAnotherHost.raw}, authorities); err != nil {
		t.Errorf("a certificate the authority signed failed: %v", err)
	}

	if err := verifyChain([][]byte{selfSigned.raw}, authorities); err == nil {
		t.Error("a certificate from another authority passed")
	}

	if err := verifyChain(nil, authorities); err == nil {
		t.Error("an empty chain passed")
	}
}

func TestSQLiteSyncsLessUnlessTheURLSaysOtherwise(t *testing.T) {
	const normal, full = 1, 2

	for query, expected := range map[string]int{
		"":                             normal,
		"?_pragma=cache_size(1000)":    normal,
		"?_pragma=synchronous(FULL)":   full,
		"?_synchronous=FULL":           full,
		"?_sync=2":                     full,
		"?_journal_mode=WAL":           normal,
		"?_pragma=journal_mode=DELETE": full,
	} {
		for _, scheme := range []string{"sqlite:", "sqlite://"} {
			url := scheme + filepath.Join(t.TempDir(), "koel.sqlite") + query
			pool, _, err := SQLiteDriver.Open(db.Config{URL: sqliteFileURL(url)})
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()

			var synchronous int
			if err := pool.QueryRowContext(t.Context(), "pragma synchronous").Scan(&synchronous); err != nil {
				t.Fatal(err)
			}

			if synchronous != expected {
				t.Errorf("%s set synchronous to %d, not %d", url, synchronous, expected)
			}
		}
	}
}
