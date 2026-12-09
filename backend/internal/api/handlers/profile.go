package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privinux/privinux/backend/internal/auth"
	"github.com/privinux/privinux/backend/internal/db"
	"github.com/privinux/privinux/backend/internal/models"
)

// RoleDTO is the JSON representation of a role.
type RoleDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ProfileDTO is the JSON representation of a user's own profile. It never includes the password hash.
type ProfileDTO struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Roles     []RoleDTO `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
}

func toRoleDTOs(roles []models.Role) []RoleDTO {
	out := make([]RoleDTO, 0, len(roles))
	for _, r := range roles {
		out = append(out, RoleDTO{ID: r.ID.String(), Name: r.Name, Description: r.Description})
	}
	return out
}

func toProfileDTO(u models.User) ProfileDTO {
	return ProfileDTO{
		ID:        u.ID.String(),
		Username:  u.Username,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Roles:     toRoleDTOs(u.Roles),
		CreatedAt: u.CreatedAt.UTC(),
	}
}

// apiError writes the JSON error shape used by the SPA routes: {"error": "message"}.
func apiError(c *gin.Context, status int, msg string) {
	c.AbortWithStatusJSON(status, gin.H{"error": msg})
}

// loadCurrentUser loads the authenticated user (with roles). On failure it writes the JSON error and returns false.
func loadCurrentUser(c *gin.Context) (models.User, bool) {
	var user models.User
	userID := c.GetString("userID")
	if userID == "" {
		apiError(c, http.StatusUnauthorized, "Authentication required")
		return user, false
	}
	if err := db.DB.Preload("Roles").Where("id = ?", userID).First(&user).Error; err != nil {
		// A valid token for a user that no longer exists is treated as unauthenticated.
		apiError(c, http.StatusUnauthorized, "Authentication required")
		return user, false
	}
	return user, true
}

// GetProfile handles GET /api/profile. Requires middleware.GinJWTMiddleware.
func GetProfile(c *gin.Context) {
	user, ok := loadCurrentUser(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toProfileDTO(user))
}

// APIUpdateProfile handles PUT /api/profile. Username is read-only.
func APIUpdateProfile(c *gin.Context) {
	user, ok := loadCurrentUser(c)
	if !ok {
		return
	}

	var req struct {
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiError(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	email := strings.TrimSpace(req.Email)
	if email == "" {
		apiError(c, http.StatusBadRequest, "Email is required")
		return
	}

	// Uniqueness is checked case-insensitively and includes soft-deleted users (the unique index does too).
	var count int64
	if err := db.DB.Unscoped().Model(&models.User{}).
		Where("LOWER(email) = LOWER(?) AND id <> ?", email, user.ID).
		Count(&count).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error updating profile")
		return
	}
	if count > 0 {
		apiError(c, http.StatusConflict, "Email is already in use")
		return
	}

	user.Email = email
	user.FirstName = strings.TrimSpace(req.FirstName)
	user.LastName = strings.TrimSpace(req.LastName)
	if err := db.DB.Model(&user).Select("Email", "FirstName", "LastName", "UpdatedAt").Updates(&user).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error updating profile")
		return
	}
	c.JSON(http.StatusOK, toProfileDTO(user))
}

// APILogout handles POST /api/logout. It does not require authentication, so it also
// works when the user is already logged out.
func APILogout(c *gin.Context) {
	auth.ClearAuthCookie(c.Writer, c.Request)
	c.Status(http.StatusNoContent)
}

// ActivityLogDTO is one item of GET /api/activity.
type ActivityLogDTO struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	IP        string    `json:"ip"`
	Details   string    `json:"details"`
}

type activityPage struct {
	Items      []ActivityLogDTO `json:"items"`
	NextCursor *string          `json:"next_cursor"`
}

// GetActivity handles GET /api/activity?cursor=&limit=&action=.
// Returns the current user's audit logs, newest first.
func GetActivity(c *gin.Context) {
	user, ok := loadCurrentUser(c)
	if !ok {
		return
	}

	limit, ok := parseLimit(c.Query("limit"))
	if !ok {
		apiError(c, http.StatusBadRequest, "Invalid limit")
		return
	}

	q := db.DB.Table("audit_logs").
		Select("audit_logs.id AS id, audit_logs.created_at AS created_at, audit_logs.action AS action, audit_logs.resource AS resource, audit_logs.ip_address AS ip, audit_logs.details AS details").
		Where("audit_logs.user_id = ? AND audit_logs.deleted_at IS NULL", user.ID).
		Order("audit_logs.created_at DESC, audit_logs.id DESC").
		Limit(limit + 1)

	if action := strings.TrimSpace(c.Query("action")); action != "" {
		q = q.Where("audit_logs.action = ?", action)
	}
	if cur := c.Query("cursor"); cur != "" {
		t, id, ok := decodeCursor(cur)
		if !ok {
			apiError(c, http.StatusBadRequest, "Invalid cursor")
			return
		}
		q = q.Where("audit_logs.created_at < ? OR (audit_logs.created_at = ? AND audit_logs.id < ?)", t, t, id)
	}

	var rows []struct {
		ID        uuid.UUID
		CreatedAt time.Time
		Action    string
		Resource  string
		IPAddress string
		Details   string
	}
	if err := q.Scan(&rows).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error fetching activity logs")
		return
	}

	page := activityPage{Items: make([]ActivityLogDTO, 0, len(rows))}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next := encodeCursor(last.CreatedAt, last.ID)
		page.NextCursor = &next
	}
	for _, r := range rows {
		page.Items = append(page.Items, ActivityLogDTO{
			ID:        r.ID.String(),
			CreatedAt: r.CreatedAt.UTC(),
			Action:    r.Action,
			Resource:  r.Resource,
			IP:        r.IPAddress,
			Details:   r.Details,
		})
	}
	c.JSON(http.StatusOK, page)
}

// ChangePassword handles POST /api/profile/password.
func ChangePassword(c *gin.Context) {
	user, ok := loadCurrentUser(c)
	if !ok {
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apiError(c, http.StatusBadRequest, "Invalid input")
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		apiError(c, http.StatusBadRequest, "Current and new passwords are required")
		return
	}

	if !auth.CheckPassword(user.Password, req.CurrentPassword) {
		apiError(c, http.StatusUnauthorized, "Current password is incorrect")
		return
	}

	if len(req.NewPassword) < 8 {
		apiError(c, http.StatusBadRequest, "New password must be at least 8 characters")
		return
	}

	hashed, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		apiError(c, http.StatusInternalServerError, "Error hashing password")
		return
	}

	user.Password = hashed
	if err := db.DB.Model(&user).Update("Password", hashed).Error; err != nil {
		apiError(c, http.StatusInternalServerError, "Error updating password")
		return
	}

	// Revoke all existing tokens for this user (force re-login)
	// TODO: Implement token revocation for all user tokens
	// For now, just return success

	c.Status(http.StatusOK)
}
