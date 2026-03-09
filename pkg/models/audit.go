package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid"`
	Action    string    `gorm:"not null"` // e.g., login, register, access
	Resource  string    `gorm:"not null"` // e.g., profile, ssh
	IPAddress string
	Timestamp time.Time `gorm:"default:now()"`
	Details   string    `gorm:"type:text"`
}
