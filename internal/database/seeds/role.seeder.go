package seeds

import (
	"fmt"

	"github.com/charmbracelet/log"
	"gorm.io/gorm"
	"justcallmesu.com/golang-base/internal/app/models"
)

var Roles = []*models.Role{
	{
		Name:        "Admin",
		Description: "Administrator role with all permissions",
		Permissions: Permissions,
	},
}

func RoleSeeder(database *gorm.DB, logger *log.Logger) error {
	logger.Info("Seeding Roles...")

	transactionError := database.Transaction(func(tx *gorm.DB) error {
		for _, role := range Roles {
			logger.Warnf("Seeding Role: %s", role.Name)

			if err := tx.Omit("Permissions").Where("name = ?", role.Name).FirstOrCreate(role).Error; err != nil {
				return fmt.Errorf("error seeding role %s: %w", role.Name, err)
			}
		}
		return nil
	})

	if transactionError != nil {
		return fmt.Errorf("seeding roles: %w", transactionError)
	}

	logger.Info("Role Seed Finished...")
	return nil
}

func RolePermissionSeeder(database *gorm.DB, logger *log.Logger) error {
	logger.Info("Seeding Role Permissions...")

	transactionError := database.Transaction(func(tx *gorm.DB) error {
		for _, role := range Roles {
			var dbRole models.Role

			logger.Debugf("Associating Permissions for Role: %s", role.Name)

			if err := tx.Where("name = ?", role.Name).First(&dbRole).Error; err != nil && err != gorm.ErrRecordNotFound {
				return fmt.Errorf("finding role %s: %w", role.Name, err)
			}

			for _, permission := range role.Permissions {
				var dbPermission models.Permission

				if err := tx.Where("code = ?", permission.Code).First(&dbPermission).Error; err != nil {
					return fmt.Errorf("finding permission %s for role %s: %w", permission.Code, role.Name, err)
				}

				err := tx.Model(&dbRole).Association("Permissions").Append(&dbPermission)
				if err != nil {
					return fmt.Errorf("associating permission %s with role %s: %w", permission.Code, role.Name, err)
				}
			}

			logger.Infof("Seeded %s Role Permissions", role.Name)
		}

		return nil
	})

	if transactionError != nil {
		return fmt.Errorf("seeding role permissions: %w", transactionError)
	}

	logger.Info("Role Permission Seed Finished...")
	return nil
}
