package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	Username      string    `gorm:"uniqueIndex;not null"`
	Email         string    `gorm:"uniqueIndex;not null"`
	Password      string    `gorm:"not null"` // Hashed
	FirstName     string
	LastName      string
	Roles         []Role `gorm:"many2many:user_roles;"`
	TotpSecret    string `gorm:"type:text"` // TOTP secret (encrypted at rest in production)
	MfaEnabled    bool   `gorm:"default:false"`
	RecoveryCodes string `gorm:"type:text"` // JSON array of recovery codes
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type Role struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string    `gorm:"uniqueIndex;not null"`
	Description string
	Policies    []Policy `gorm:"many2many:role_policies;"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

type Policy struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string    `gorm:"uniqueIndex;not null"`
	Description string
	Rules       string `gorm:"type:text"` // JSON or YAML rules
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (p *Policy) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// SSHCA stores the SSH Certificate Authority keypair.
// There should only be one record (singleton pattern).
type SSHCA struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	CertPEM   string    `gorm:"type:text;not null"`
	KeyPEM    string    `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (s *SSHCA) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

// RevokedToken stores a revoked JWT by its JTI (JWT ID) with an expiry.
// The JTI is the primary key; rows are pruned after expires_at passes.
type RevokedToken struct {
	JTI       string    `gorm:"type:uuid;primaryKey"`
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time
}

// SSHCertificate stores metadata about an issued SSH certificate.
// Used for /overview display and future KRL revocation.
type SSHCertificate struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;not null;index"`
	Serial      uint64    `gorm:"not null;uniqueIndex"`
	KeyID       string    `gorm:"not null"`  // username
	Principals  string    `gorm:"type:text"` // JSON array of principals
	Extensions  string    `gorm:"type:text"` // JSON array of extensions
	ValidAfter  time.Time `gorm:"not null"`
	ValidBefore time.Time `gorm:"not null;index"`
	PublicKeyFP string    `gorm:"not null"` // SHA256 fingerprint of the public key
	Revoked     bool      `gorm:"default:false"`
	RevokedAt   *time.Time
	CreatedAt   time.Time
}

func (s *SSHCertificate) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}
