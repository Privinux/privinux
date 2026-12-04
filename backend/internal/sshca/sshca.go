package sshca

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"time"

	"golang.org/x/crypto/ssh"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

var (
	ErrInvalidCAPEM    = fmt.Errorf("invalid CA PEM")
	ErrInvalidCAKeyPEM = fmt.Errorf("invalid CA key PEM")
	ErrCANotFound      = fmt.Errorf("SSH CA not found in database")
)

// LoadCAFromDB loads the SSH CA from the database.
// Returns the cert and key PEM, or generates a new one if not found.
func LoadOrGenerateCA() ([]byte, []byte, error) {
	var ca models.SSHCA
	err := db.DB.First(&ca).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Generate new CA
			certPEM, keyPEM, err := GenerateCACert()
			if err != nil {
				return nil, nil, err
			}
			// Save to database
			ca = models.SSHCA{
				CertPEM: string(certPEM),
				KeyPEM:  string(keyPEM),
			}
			if err := db.DB.Create(&ca).Error; err != nil {
				return nil, nil, fmt.Errorf("save CA to database: %w", err)
			}
			return certPEM, keyPEM, nil
		}
		return nil, nil, err
	}
	return []byte(ca.CertPEM), []byte(ca.KeyPEM), nil
}

// GetCAPublicKey returns the CA public key in OpenSSH authorized_keys format.
func GetCAPublicKey() (string, error) {
	var ca models.SSHCA
	err := db.DB.First(&ca).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", ErrCANotFound
		}
		return "", err
	}

	// Parse the certificate to get the public key
	certBlock, _ := pem.Decode([]byte(ca.CertPEM))
	if certBlock == nil || certBlock.Type != "CERTIFICATE" {
		return "", fmt.Errorf("invalid CA cert PEM in database")
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return "", fmt.Errorf("parse CA cert: %w", err)
	}

	// Convert to SSH public key
	sshPubKey, err := ssh.NewPublicKey(cert.PublicKey)
	if err != nil {
		return "", fmt.Errorf("convert to SSH public key: %w", err)
	}

	// Return in authorized_keys format
	return string(ssh.MarshalAuthorizedKey(sshPubKey)), nil
}

func GenerateCACert() ([]byte, []byte, error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"Privinux"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return nil, nil, err
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})

	return certPEM, keyPEM, nil
}

func SignUserCert(caCert, caKey []byte, username string, pubKey ssh.PublicKey) ([]byte, error) {
	// Parse CA certificate
	caBlock, _ := pem.Decode(caCert)
	if caBlock == nil || caBlock.Type != "CERTIFICATE" {
		return nil, ErrInvalidCAPEM
	}
	_, err := x509.ParseCertificate(caBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse CA certificate: %w", err)
	}

	// Parse CA private key
	keyBlock, _ := pem.Decode(caKey)
	if keyBlock == nil || keyBlock.Type != "RSA PRIVATE KEY" {
		return nil, ErrInvalidCAKeyPEM
	}
	caKeyParsed, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse CA private key: %w", err)
	}

	// Create signer
	signer, err := ssh.NewSignerFromKey(caKeyParsed)
	if err != nil {
		return nil, fmt.Errorf("create SSH signer: %w", err)
	}

	// Create user cert
	now := time.Now()
	template := ssh.Certificate{
		Key:             pubKey,
		Serial:          1,
		CertType:        ssh.UserCert,
		KeyId:           username,
		ValidPrincipals: []string{username},
		ValidAfter:      uint64(now.Unix()),
		ValidBefore:     uint64(now.Add(24 * time.Hour).Unix()),
	}

	err = template.SignCert(rand.Reader, signer)
	if err != nil {
		return nil, fmt.Errorf("sign user certificate: %w", err)
	}

	return ssh.MarshalAuthorizedKey(&template), nil
}
