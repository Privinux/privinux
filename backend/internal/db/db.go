package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/privinux/privinux/backend/internal/models"
)

var DB *gorm.DB

func InitDB(dsn string) {
	var err error
	var dialector gorm.Dialector

	if isOracleDSN(dsn) {
		dialector, err = openOracleDialector(dsn)
		if err != nil {
			log.Fatal("Failed to connect to Oracle:", err)
		}
	} else {
		// Default to PostgreSQL
		dialector = postgres.Open(dsn)
	}

	DB, err = gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate
	if err := DB.AutoMigrate(&models.User{}, &models.Role{}, &models.Policy{}, &models.AuditLog{}, &models.RevokedToken{}, &models.SSHCA{}, &models.SSHCertificate{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
}
