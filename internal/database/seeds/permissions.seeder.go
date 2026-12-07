package seeds

import (
	"fmt"

	"github.com/charmbracelet/log"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"justcallmesu.com/golang-base/internal/app/models"
)

var Permissions = []models.Permission{
	{
		Code:        models.PERMISSION_CREATE_USER,
		Group:       "User Management",
		Description: "Permission to create a new user",
	},
	{
		Code:        models.PERMISSION_UPDATE_USER,
		Group:       "User Management",
		Description: "Permission to edit an existing user",
	},
	{
		Code:        models.PERMISSION_DELETE_USER,
		Group:       "User Management",
		Description: "Permission to delete a user",
	},
	{
		Code:        models.PERMISSION_VIEW_USER,
		Group:       "User Management",
		Description: "Permission to view user details",
	},
	{
		Code:        models.PERMISSION_CREATE_ROLE,
		Group:       "Role Management",
		Description: "Permission to create a new role",
	},
	{
		Code:        models.PERMISSION_UPDATE_ROLE,
		Group:       "Role Management",
		Description: "Permission to edit an existing role",
	},
	{
		Code:        models.PERMISSION_DELETE_ROLE,
		Group:       "Role Management",
		Description: "Permission to delete a role",
	},
	{
		Code:        models.PERMISSION_VIEW_ROLE,
		Group:       "Role Management",
		Description: "Permission to view role details",
	},
}

func PermissionSeeder(database *gorm.DB, logger *log.Logger) error {

	logger.Info("Running Permission Seeders...")

	transactionError := database.Transaction(func(tx *gorm.DB) error {

		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "code"}},
			DoUpdates: clause.AssignmentColumns([]string{"group", "description"}),
		}).Create(&Permissions).Error

	})

	if transactionError != nil {
		return fmt.Errorf("seeding permissions: %w", transactionError)
	}

	logger.Info("Permission Seed Finished...")
	return nil
}
