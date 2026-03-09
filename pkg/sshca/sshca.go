package sshca

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"time"

	"golang.org/x/crypto/ssh"
)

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
	// Parse CA
	caBlock, _ := pem.Decode(caCert)
	_, err := x509.ParseCertificate(caBlock.Bytes)

	keyBlock, _ := pem.Decode(caKey)
	caKeyParsed, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, err
	}

	// Create signer
	signer, err := ssh.NewSignerFromKey(caKeyParsed)
	if err != nil {
		return nil, err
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
		return nil, err
	}

	return ssh.MarshalAuthorizedKey(&template), nil
}
