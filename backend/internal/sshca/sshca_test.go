package sshca

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
	"golang.org/x/crypto/ssh"
)

func TestMain(m *testing.M) {
	// Set up in-memory database for tests
	testDB, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	sqlDB, _ := testDB.DB()
	sqlDB.SetMaxOpenConns(1)
	if err := testDB.AutoMigrate(&models.User{}, &models.Role{}, &models.SSHCA{}, &models.SSHCertificate{}); err != nil {
		panic(err)
	}
	db.DB = testDB

	// Create test roles
	roles := []models.Role{
		{Name: "admin", Description: "Administrators"},
		{Name: "developer", Description: "Developers"},
		{Name: "user", Description: "Users"},
		{Name: "service", Description: "Service accounts"},
	}
	for _, r := range roles {
		db.DB.Create(&r)
	}

	os.Exit(m.Run())
}

func TestGenerateCACertReturnsValidPEM(t *testing.T) {
	certPEM, keyPEM, err := GenerateCACert()
	if err != nil {
		t.Fatalf("GenerateCACert failed: %v", err)
	}

	if len(certPEM) == 0 {
		t.Fatal("expected non-empty cert PEM")
	}
	if len(keyPEM) == 0 {
		t.Fatal("expected non-empty key PEM")
	}

	// Verify cert PEM can be parsed
	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		t.Fatal("failed to decode cert PEM")
	}
	if certBlock.Type != "CERTIFICATE" {
		t.Errorf("expected CERTIFICATE block, got %s", certBlock.Type)
	}
	_, err = x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		t.Errorf("failed to parse certificate: %v", err)
	}

	// Verify key PEM can be parsed
	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		t.Fatal("failed to decode key PEM")
	}
	if keyBlock.Type != "RSA PRIVATE KEY" {
		t.Errorf("expected RSA PRIVATE KEY block, got %s", keyBlock.Type)
	}
	_, err = x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		t.Errorf("failed to parse private key: %v", err)
	}
}

func TestSignUserCertWithValidCA(t *testing.T) {
	// Generate a CA
	caCertPEM, caKeyPEM, err := GenerateCACert()
	if err != nil {
		t.Fatalf("GenerateCACert failed: %v", err)
	}

	// Generate a user key pair
	userPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate user key: %v", err)
	}
	userPubKey, err := ssh.NewPublicKey(&userPriv.PublicKey)
	if err != nil {
		t.Fatalf("failed to create SSH public key: %v", err)
	}

	// Sign a user cert
	cert, err := SignUserCert(caCertPEM, caKeyPEM, "testuser", userPubKey)
	if err != nil {
		t.Fatalf("SignUserCert failed: %v", err)
	}

	if len(cert) == 0 {
		t.Fatal("expected non-empty certificate")
	}

	// Verify the certificate can be parsed
	pubKey, _, _, _, err := ssh.ParseAuthorizedKey(cert)
	if err != nil {
		t.Fatalf("failed to parse signed certificate: %v", err)
	}
	if pubKey == nil {
		t.Fatal("parsed public key is nil")
	}

	// We can't easily verify the cert without the CA public key, but we can check it parses
	_ = pubKey
}

func TestSignUserCertRejectsInvalidCAPEM(t *testing.T) {
	userPriv, _ := rsa.GenerateKey(rand.Reader, 2048)
	userPubKey, _ := ssh.NewPublicKey(&userPriv.PublicKey)

	// Test with invalid cert PEM
	_, err := SignUserCert([]byte("invalid"), []byte("invalid"), "testuser", userPubKey)
	if err == nil {
		t.Fatal("expected error with invalid CA PEM")
	}

	// Test with valid cert PEM but invalid key PEM
	caCertPEM, _, _ := GenerateCACert()
	_, err = SignUserCert(caCertPEM, []byte("invalid key"), "testuser", userPubKey)
	if err == nil {
		t.Fatal("expected error with invalid CA key PEM")
	}
}

func TestSignUserCertHandlesNilPEMBlocks(t *testing.T) {
	userPriv, _ := rsa.GenerateKey(rand.Reader, 2048)
	userPubKey, _ := ssh.NewPublicKey(&userPriv.PublicKey)

	// Empty PEM should not panic
	_, err := SignUserCert([]byte(""), []byte(""), "testuser", userPubKey)
	if err == nil {
		t.Fatal("expected error with empty PEM")
	}

	// PEM with no blocks
	_, err = SignUserCert([]byte("not a pem"), []byte("not a pem"), "testuser", userPubKey)
	if err == nil {
		t.Fatal("expected error with non-PEM data")
	}
}

func TestCACertIsValidForOneYear(t *testing.T) {
	certPEM, _, err := GenerateCACert()
	if err != nil {
		t.Fatal(err)
	}

	certBlock, _ := pem.Decode(certPEM)
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	// Should be valid for ~1 year
	expectedExpiry := time.Now().Add(365 * 24 * time.Hour)
	if cert.NotAfter.Before(expectedExpiry.Add(-24*time.Hour)) || cert.NotAfter.After(expectedExpiry.Add(24*time.Hour)) {
		t.Errorf("CA cert expiry %v not within expected range ~%v", cert.NotAfter, expectedExpiry)
	}
}

func TestCACertHasCorrectUsage(t *testing.T) {
	certPEM, _, err := GenerateCACert()
	if err != nil {
		t.Fatal(err)
	}

	certBlock, _ := pem.Decode(certPEM)
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	if cert.KeyUsage&x509.KeyUsageCertSign == 0 {
		t.Error("CA cert missing KeyUsageCertSign")
	}
	if cert.KeyUsage&x509.KeyUsageCRLSign == 0 {
		t.Error("CA cert missing KeyUsageCRLSign")
	}
	if !cert.IsCA {
		t.Error("CA cert should have IsCA=true")
	}
	if !cert.BasicConstraintsValid {
		t.Error("CA cert should have BasicConstraintsValid=true")
	}
}
