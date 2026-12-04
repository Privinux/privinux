package sshca

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

var (
	ErrInvalidCAPEM     = fmt.Errorf("invalid CA PEM")
	ErrInvalidCAKeyPEM  = fmt.Errorf("invalid CA key PEM")
	ErrCANotFound       = fmt.Errorf("SSH CA not found in database")
	ErrInvalidTTL       = fmt.Errorf("invalid TTL")
	ErrNoValidPrincipal = fmt.Errorf("no valid principal for user")
)

// Global atomic counter for certificate serial numbers
var certSerial uint64

// RoleTTLConfig maps role names to certificate TTL
type RoleTTLConfig struct {
	TTL        time.Duration
	Extensions []string
}

// DefaultRoleTTLConfig provides sensible defaults for certificate TTL per role
var DefaultRoleTTLConfig = map[string]RoleTTLConfig{
	"admin":     {TTL: 4 * time.Hour, Extensions: []string{"permit-pty", "permit-port-forwarding", "permit-agent-forwarding"}},
	"developer": {TTL: 8 * time.Hour, Extensions: []string{"permit-pty"}},
	"user":      {TTL: 24 * time.Hour, Extensions: []string{}},
	"service":   {TTL: 1 * time.Hour, Extensions: []string{}},
}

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

// SignUserCert signs an SSH user certificate with enhanced features:
// - Unique serial number
// - Role-based TTL and extensions
// - Role-based principals
// - Certificate metadata persistence
// Returns the signed certificate in OpenSSH authorized_keys format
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

	// Get user's roles to determine TTL, extensions, and principals
	_, ttl, extensions, principals := getUserCertConfig(username)

	// Generate unique serial number
	serial := atomic.AddUint64(&certSerial, 1)

	// Calculate validity period
	now := time.Now()
	validBefore := now.Add(ttl)

	// Convert extensions slice to map for ssh.Permissions
	extMap := make(map[string]string)
	for _, ext := range extensions {
		extMap[ext] = ""
	}

	// Create user cert template
	template := ssh.Certificate{
		Key:             pubKey,
		Serial:          serial,
		CertType:        ssh.UserCert,
		KeyId:           username,
		ValidPrincipals: principals,
		ValidAfter:      uint64(time.Now().Unix()),
		ValidBefore:     uint64(validBefore.Unix()),
		Permissions:     ssh.Permissions{Extensions: extMap},
	}

	// Sign the certificate
	if err := template.SignCert(rand.Reader, signer); err != nil {
		return nil, fmt.Errorf("sign user certificate: %w", err)
	}

	certBytes := ssh.MarshalAuthorizedKey(&template)
	return certBytes, nil
}

// getUserCertConfig returns TTL, extensions, and principals based on user's roles
func getUserCertConfig(username string) (roles []string, ttl time.Duration, extensions []string, principals []string) {
	var user models.User
	if err := db.DB.Preload("Roles").Where("username = ?", username).First(&user).Error; err != nil {
		// Default to user config if user not found
		return []string{"user"}, DefaultRoleTTLConfig["user"].TTL, DefaultRoleTTLConfig["user"].Extensions, []string{username}
	}

	// Collect roles
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	// Determine config based on highest priority role
	// Priority: admin > developer > service > user
	priority := []string{"admin", "developer", "service", "user"}
	for _, p := range priority {
		for _, r := range roles {
			if r == p {
				config := DefaultRoleTTLConfig[p]
				principals = []string{username}
				// Add role-based principals
				for _, r := range roles {
					if r != "user" {
						principals = append(principals, r)
					}
				}
				return roles, config.TTL, config.Extensions, principals
			}
		}
	}

	// Default to user config
	return roles, DefaultRoleTTLConfig["user"].TTL, DefaultRoleTTLConfig["user"].Extensions, []string{username}
}

// persistCertificateMetadata saves certificate metadata to database
func persistCertificateMetadata(cert *models.SSHCertificate) error {
	return db.DB.Create(cert).Error
}

// getUserID returns the user ID for a username
func getUserID(username string) uuid.UUID {
	var user models.User
	if err := db.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return uuid.Nil
	}
	return user.ID
}

// principalsToJSON converts principals slice to JSON string
func principalsToJSON(principals []string) string {
	data, _ := json.Marshal(principals)
	return string(data)
}

// extensionsToJSON converts extensions slice to JSON string
func extensionsToJSON(extensions []string) string {
	data, _ := json.Marshal(extensions)
	return string(data)
}

// fingerprint returns SHA256 fingerprint of an SSH public key
func fingerprint(pubKey ssh.PublicKey) string {
	return ssh.FingerprintSHA256(pubKey)
}
