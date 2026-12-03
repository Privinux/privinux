package audit

import (
	"github.com/google/uuid"
	"github.com/privinux/privinux/pkg/db"
	"github.com/privinux/privinux/pkg/models"
	"time"
)

func LogAction(userID uuid.UUID, action, resource, ip, details string) {
	log := models.AuditLog{
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		IPAddress: ip,
		Details:   details,
		Timestamp: time.Now(),
	}
	db.DB.Create(&log)
}
