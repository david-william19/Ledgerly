package auth

import (
	"time"

	"github.com/google/uuid"
)

// RoleSuperAdmin is the platform-level role that grants cross-firm management.
const RoleSuperAdmin = "SuperAdmin"

// PlatformFirmID is the reserved firm that hosts platform admins (superadmins).
var PlatformFirmID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

type User struct {
	ID           uuid.UUID
	FirmID       uuid.UUID
	Email        string
	PasswordHash string
	Name         string
	Status       string
	LastLoginAt  *time.Time
	Roles        []string
}

func (u User) isActive() bool {
	return u.Status == "active"
}
