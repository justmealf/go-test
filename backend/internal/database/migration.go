package database

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"helpdesk-backend/internal/domain"
)

func InitDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}

func MigrateUp(db *gorm.DB) error {
	log.Println("Running Database Migrations...")

	db.Exec(`CREATE EXTENSION IF NOT EXISTS "pgcrypto";`)

	err := db.AutoMigrate(
		&domain.User{},
		&domain.Category{},
		&domain.Ticket{},
		&domain.TicketComment{},
		&domain.TicketHistory{},
		&domain.Attachment{},
	)

	if err != nil {
		return fmt.Errorf("auto migration failed: %w", err)
	}

	log.Println("Migrations executed successfully!")
	return SeedInitialData(db)
}

func MigrateDown(db *gorm.DB) error {
	log.Println("Dropping all tables...")
	return db.Migrator().DropTable(
		&domain.Attachment{},
		&domain.TicketHistory{},
		&domain.TicketComment{},
		&domain.Ticket{},
		&domain.Category{},
		&domain.User{},
		&domain.Attachment{},
	)
}

func SeedInitialData(db *gorm.DB) error {
	var count int64
	db.Model(&domain.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	log.Println("Seeding initial data...")

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.DefaultCost)

	users := []domain.User{
		{
			Name:     "System Admin",
			Email:    "admin@helpdesk.com",
			Password: string(hashedPassword),
			Role:     domain.RoleAdmin,
		},
		{
			Name:     "IT Support Agent",
			Email:    "agent@helpdesk.com",
			Password: string(hashedPassword),
			Role:     domain.RoleAgent,
		},
		{
			Name:     "John Client",
			Email:    "client@helpdesk.com",
			Password: string(hashedPassword),
			Role:     domain.RoleClient,
		},
	}

	if err := db.Create(&users).Error; err != nil {
		return err
	}

	categories := []domain.Category{
		{Name: "Hardware", Description: "Laptop, Monitor, Printer, Keyboard"},
		{Name: "Network", Description: "VPN, Wi-Fi, Internet Connection"},
		{Name: "Software & App", Description: "OS, Email, License, Bug"},
		{Name: "Access & Permission", Description: "Account Locked, Role Access Request"},
	}

	return db.Create(&categories).Error
}
