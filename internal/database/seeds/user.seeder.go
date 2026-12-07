package seeds

import (
	"fmt"

	"github.com/charmbracelet/log"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"justcallmesu.com/golang-base/internal/app/models"
	"justcallmesu.com/golang-base/internal/config"
)

type UserSeederModel struct {
	*models.User
	TargetRole string
}

var Users = []*UserSeederModel{
	{
		User: &models.User{
			Username: "admin",
			Password: "youradminpasswordmaybe",
			FullName: "Administrator",
		},
		TargetRole: "Admin",
	},
}

func UserSeeder(database *gorm.DB, logger *log.Logger, configData *config.Config) error {

	logger.Info("Running User Seeders...")

	transactionError := database.Transaction(func(tx *gorm.DB) error {

		for _, userSeeder := range Users {
			logger.Warnf("Seeding user %s", userSeeder.Username)

			var user = *userSeeder.User

			if user.Username == "admin" {
				if configData.AdminPassword == "" {
					logger.Warn("SEED_ADMIN_PASSWORD is not set, using default password for admin user")
					user.Password = "superadminpassword"
				} else {
					user.Password = configData.AdminPassword
				}
			}

			if err := user.SetPassword(user.Password); err != nil {
				return fmt.Errorf("setting password for user %s: %w", user.Username, err)
			}

			if err := tx.Model(&models.User{}).Where("username = ?", user.Username).First(&user).Take(&user).Error; err != nil && err != gorm.ErrRecordNotFound {
				return fmt.Errorf("finding user %s: %w", userSeeder.Username, err)
			}

			if user.ID.UUID != uuid.Nil {
				logger.Warnf("User %s already exists, skipping seeding", userSeeder.Username)
				continue
			} else {
				logger.Warnf("Creating user %s", userSeeder.Username)
				if err := tx.Create(&user).Error; err != nil {
					return fmt.Errorf("creating user %s: %w", userSeeder.Username, err)
				}
			}

			if userSeeder.TargetRole == "" {
				logger.Warnf("No target role specified for user %s, skipping role assignment", userSeeder.Username)
				continue
			}

			var role models.Role
			if err := tx.Where("name = ?", userSeeder.TargetRole).First(&role).Error; err != nil {
				return fmt.Errorf("finding role %s for user %s: %w", userSeeder.TargetRole, userSeeder.Username, err)
			}

			if err := tx.Model(&user).Session(&gorm.Session{SkipHooks: true}).Association("Role").Replace(&role); err != nil {
				return fmt.Errorf("assigning role %s to user %s: %w", userSeeder.TargetRole, userSeeder.Username, err)
			}
		}

		return nil
	})

	if transactionError != nil {
		return fmt.Errorf("seeding users: %w", transactionError)
	}

	logger.Info("User Seed Finished...")

	return nil
}
