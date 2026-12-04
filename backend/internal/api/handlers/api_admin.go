package handlers

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
)

// parseLimit reads ?limit= (default 20, max 100). Returns false if it is not a positive integer.
func parseLimit(raw string) (int, bool) {
	if raw == "" {
		return defaultPageLimit, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, false
	}
	if n > maxPageLimit {
		n = maxPageLimit
	}
	return n, true
}

// Cursors are opaque to clients: base64url("<created_at RFC3339Nano UTC>|<id>").
func encodeCursor(t time.Time, id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(t.UTC().Format(time.RFC3339Nano) + "|" + id.String()))
}

func decodeCursor(s string) (time.Time, uuid.UUID, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	ts, idStr, found := strings.Cut(string(raw), "|")
	if !found {
		return time.Time{}, uuid.Nil, false
	}
	t, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	return t, id, true
}

// AdminUserDTO is one item of GET /api/admin/users.
type AdminUserDTO struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Roles     []RoleDTO `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
}

type userPage struct {
	Items      []AdminUserDTO `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

// APIListUsers handles GET /api/admin/users?cursor=&limit=. Newest first.
func APIListUsers(c *gin.Context) {
	limit, ok := parseLimit(c.Query("limit"))
	if !ok {
		apiError(c, http.StatusBadRequest, "Invalid limit")
		return
	}

	q := db.DB.Preload("Roles").Order("users.created_at DESC, users.id DESC").Limit(limit + 1)
	if cur := c.Query("cursor"); cur != "" {
		t, id, ok := decodeCursor(cur)
		if !ok {
			apiError(c, http.StatusBadRequest, "Invalid cursor")
			return
		}
		q = q.Where("users.created_at < ? OR (users.created_at = ? AND users.id < ?)", t, t, id)
	}

	var users []models.User
	if err := q.Find(&users).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error fetching users")
		return
	}

	page := userPage{Items: make([]AdminUserDTO, 0, len(users))}
	if len(users) > limit {
		users = users[:limit]
		last := users[len(users)-1]
		next := encodeCursor(last.CreatedAt, last.ID)
		page.NextCursor = &next
	}
	for _, u := range users {
		page.Items = append(page.Items, AdminUserDTO{
			ID:        u.ID.String(),
			Username:  u.Username,
			Email:     u.Email,
			Roles:     toRoleDTOs(u.Roles),
			CreatedAt: u.CreatedAt.UTC(),
		})
	}
	c.JSON(http.StatusOK, page)
}

// AdminUserDetailDTO is one item of GET /api/admin/users/:id.
type AdminUserDetailDTO struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Roles     []RoleDTO `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GetAdminUser handles GET /api/admin/users/:id.
func GetAdminUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		apiError(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user models.User
	if err := db.DB.Preload("Roles").First(&user, "id = ?", id).Error; err != nil {
		apiError(c, http.StatusNotFound, "User not found")
		return
	}

	c.JSON(http.StatusOK, AdminUserDetailDTO{
		ID:        user.ID.String(),
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Roles:     toRoleDTOs(user.Roles),
		CreatedAt: user.CreatedAt.UTC(),
		UpdatedAt: user.UpdatedAt.UTC(),
	})
}

// UpdateAdminUser handles PATCH /api/admin/users/:id.
func UpdateAdminUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		apiError(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user models.User
	if err := db.DB.First(&user, "id = ?", id).Error; err != nil {
		apiError(c, http.StatusNotFound, "User not found")
		return
	}

	var req struct {
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiError(c, http.StatusBadRequest, "Invalid input")
		return
	}

	email := strings.TrimSpace(req.Email)
	if email != "" {
		// Check uniqueness (case-insensitive, includes soft-deleted)
		var count int64
		if err := db.DB.Unscoped().Model(&models.User{}).
			Where("LOWER(email) = LOWER(?) AND id <> ?", email, user.ID).
			Count(&count).Error; err != nil {
			apiError(c, http.StatusInternalServerError, "Error updating user")
			return
		}
		if count > 0 {
			apiError(c, http.StatusConflict, "Email is already in use")
			return
		}
		user.Email = email
	}

	user.FirstName = strings.TrimSpace(req.FirstName)
	user.LastName = strings.TrimSpace(req.LastName)

	if err := db.DB.Model(&user).Select("Email", "FirstName", "LastName", "UpdatedAt").Updates(&user).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error updating user")
		return
	}

	c.JSON(http.StatusOK, AdminUserDetailDTO{
		ID:        user.ID.String(),
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Roles:     toRoleDTOs(user.Roles),
		CreatedAt: user.CreatedAt.UTC(),
		UpdatedAt: user.UpdatedAt.UTC(),
	})
}

// DeleteAdminUser handles DELETE /api/admin/users/:id.
func DeleteAdminUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		apiError(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var user models.User
	if err := db.DB.First(&user, "id = ?", id).Error; err != nil {
		apiError(c, http.StatusNotFound, "User not found")
		return
	}

	if err := db.DB.Delete(&user).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error deleting user")
		return
	}

	c.Status(http.StatusNoContent)
}

// AuditLogDTO is one item of GET /api/admin/audit.
type AuditLogDTO struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	User      *string   `json:"user"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	IP        string    `json:"ip"`
	Details   string    `json:"details"`
}

type auditPage struct {
	Items      []AuditLogDTO `json:"items"`
	NextCursor *string       `json:"next_cursor"`
}

type auditRow struct {
	ID        uuid.UUID
	CreatedAt time.Time
	Username  *string
	Action    string
	Resource  string
	IPAddress string
	Details   string
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// APIListAuditLogs handles GET /api/admin/audit?cursor=&limit=&action=&user=. Newest first.
func APIListAuditLogs(c *gin.Context) {
	limit, ok := parseLimit(c.Query("limit"))
	if !ok {
		apiError(c, http.StatusBadRequest, "Invalid limit")
		return
	}

	q := db.DB.Table("audit_logs").
		Select("audit_logs.id AS id, audit_logs.created_at AS created_at, users.username AS username, " +
			"audit_logs.action AS action, audit_logs.resource AS resource, " +
			"audit_logs.ip_address AS ip_address, audit_logs.details AS details").
		Joins("LEFT JOIN users ON users.id = audit_logs.user_id").
		Where("audit_logs.deleted_at IS NULL").
		Order("audit_logs.created_at DESC, audit_logs.id DESC").
		Limit(limit + 1)

	if action := strings.TrimSpace(c.Query("action")); action != "" {
		q = q.Where("audit_logs.action = ?", action)
	}
	if user := strings.TrimSpace(c.Query("user")); user != "" {
		q = q.Where(`LOWER(users.username) LIKE ? ESCAPE '\'`, "%"+likeEscaper.Replace(strings.ToLower(user))+"%")
	}
	if cur := c.Query("cursor"); cur != "" {
		t, id, ok := decodeCursor(cur)
		if !ok {
			apiError(c, http.StatusBadRequest, "Invalid cursor")
			return
		}
		q = q.Where("audit_logs.created_at < ? OR (audit_logs.created_at = ? AND audit_logs.id < ?)", t, t, id)
	}

	var rows []auditRow
	if err := q.Scan(&rows).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error fetching audit logs")
		return
	}

	page := auditPage{Items: make([]AuditLogDTO, 0, len(rows))}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next := encodeCursor(last.CreatedAt, last.ID)
		page.NextCursor = &next
	}
	for _, r := range rows {
		page.Items = append(page.Items, AuditLogDTO{
			ID:        r.ID.String(),
			CreatedAt: r.CreatedAt.UTC(),
			User:      r.Username,
			Action:    r.Action,
			Resource:  r.Resource,
			IP:        r.IPAddress,
			Details:   r.Details,
		})
	}
	c.JSON(http.StatusOK, page)
}
