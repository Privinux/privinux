package audit

import (
	"net"
	"time"

	"github.com/google/uuid"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// LogAction records an event. The address is stored without its port.
func LogAction(userID uuid.UUID, action, resource, addr, details string) {
	log := models.AuditLog{
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		IPAddress: hostOnly(addr),
		Details:   details,
		Timestamp: time.Now(),
	}
	db.DB.Create(&log)
}

// hostOnly turns "[::1]:50549" into "::1" and "10.0.0.5:1234" into "10.0.0.5".
// An address without a port is returned unchanged.
func hostOnly(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}
