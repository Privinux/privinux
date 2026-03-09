package audit

import (
"github.com/google/uuid"
"github.com/privinux/privinux/pkg/db"
"github.com/privinux/privinux/pkg/models"
)

func LogAction(userID uuid.UUID, action, resource, ip, details string) {
log := models.AuditLog{
UserID:    userID,
Action:    action,
Resource:  resource,
IPAddress: ip,
Details:   details,
}
db.DB.Create(&log)
}
