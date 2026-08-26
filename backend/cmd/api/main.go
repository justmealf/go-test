package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"helpdesk-backend/internal/database"
	"helpdesk-backend/internal/delivery/http/handler"
	"helpdesk-backend/internal/delivery/http/middleware"
	"helpdesk-backend/internal/pkg/storage"
	"helpdesk-backend/internal/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	action := flag.String("action", "", "Database migration action: 'up' or 'down'")
	flag.Parse()

	// dsn := "host=postgres user=postgres password=postgres_secret_pass dbname=helpdesk_db port=5432 sslmode=disable"
	dbHost := getEnv("DB_HOST", "localhost")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "")
	dbName := getEnv("DB_NAME", "helpdesk_db")
	dbPort := getEnv("DB_PORT", "5432")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", dbHost, dbUser, dbPassword, dbName, dbPort)

	db, err := database.InitDB(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	switch *action {
	case "up":
		log.Println("Executing migration UP...")
		if err := database.MigrateUp(db); err != nil {
			log.Fatalf("Migration UP failed: %v", err)
		}
		log.Println("Migration UP completed successfully.")
		os.Exit(0) // Hentikan eksekusi setelah migrasi selesai

	case "down":
		log.Println("Executing migration DOWN...")
		if err := database.MigrateDown(db); err != nil {
			log.Fatalf("Migration DOWN failed: %v", err)
		}
		log.Println("Migration DOWN completed successfully.")
		os.Exit(0)

	case "":
		log.Println("No migration flag provided. Running Auto-Migrate UP and starting server...")
		if err := database.MigrateUp(db); err != nil {
			log.Fatalf("Auto Migration failed: %v", err)
		}

	default:
		log.Fatalf("Unknown action '%s'. Allowed actions: 'up', 'down'", *action)
	}

	r := gin.Default()

	r.Use(middleware.CORSProtection())

	r.Use(middleware.CSRFProtection())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "OK", "message": "Server is running smoothly"})
	})

	authHandler := handler.NewAuthHandler(db)
	ticketRepo := repository.NewTicketRepository(db)
	storageClient, err := storage.InitMinIO()
	if err != nil {
		log.Printf("MinIO Storage initialized with warning: %v", err)
	}
	ticketHandler := handler.NewTicketHandler(ticketRepo, storageClient)
	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", authHandler.Login)
		api.POST("/auth/logout", authHandler.Logout)

		protected := api.Group("")
		protected.Use(middleware.Authenticate())
		{
			protected.GET("/auth/me", authHandler.Me)
			protected.POST("/tickets", ticketHandler.Create)
			protected.GET("/tickets", ticketHandler.GetAll)

			protected.POST("/tickets/:id/attachments", ticketHandler.UploadAttachment)

			agentOnly := protected.Group("/admin")
			agentOnly.Use(middleware.AuthorizeRole("ADMIN", "AGENT"))
			{
				agentOnly.GET("/dashboard", func(c *gin.Context) {
					c.JSON(200, gin.H{"success": true, "message": "Welcome to Support Agent Dashboard"})
				})
				agentOnly.PATCH("/tickets/:id/status", ticketHandler.UpdateStatus)
			}

		}
	}

	r.Run(":8080")
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
