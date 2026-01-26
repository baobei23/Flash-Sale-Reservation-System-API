package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/env"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

func Seed(store repository.Repository, db *sql.DB) {
	ctx := context.Background()

	adminEmail := env.GetString("ADMIN_EMAIL", "")
	adminPassword := env.GetString("ADMIN_PASSWORD", "")

	if adminEmail != "" || adminPassword != "" {
		if adminEmail == "" || adminPassword == "" {
			log.Fatal("To seed an admin, both ADMIN_EMAIL and ADMIN_PASSWORD must be provided")
		}
		seedAdmin(ctx, db, adminEmail, adminPassword)
	} else {
		fmt.Println("No admin credentials provided. Skipping admin seed.")
	}

	seedItems(ctx, store, db)
}

func seedAdmin(ctx context.Context, db *sql.DB, email, password string) {
	// Check if user exists
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := db.QueryRowContext(ctx, checkQuery, email).Scan(&exists)
	if err != nil {
		log.Fatalf("Failed to check if admin exists: %v", err)
	}

	if exists {
		fmt.Printf("Admin with email '%s' already exists. Skipping.\n", email)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Insert admin (role_id 2 based on migration)
	insertQuery := `
		INSERT INTO users (email, password, role_id, created_at, updated_at)
		VALUES ($1, $2, 2, NOW(), NOW())
		RETURNING id
	`

	var id int64
	err = db.QueryRowContext(ctx, insertQuery, email, hashedPassword).Scan(&id)
	if err != nil {
		log.Fatalf("Failed to create admin user: %v", err)
	}

	fmt.Printf("Admin user created successfully with ID: %d\n", id)
}

func seedItems(ctx context.Context, store repository.Repository, db *sql.DB) {
	// Check if items already exist
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&count)
	if err != nil {
		log.Fatalf("Failed to check item count: %v", err)
	}

	if count > 0 {
		fmt.Printf("Items table already has %d items. Skipping item seed.\n", count)
		return
	}

	fmt.Println("Seeding items...")
	for i := 1; i <= 50; i++ {
		item := &repository.Item{
			Name:        fmt.Sprintf("Flash Sale Item %d", i),
			Description: fmt.Sprintf("This is a description for generic flash sale item #%d. It is very cheap!", i),
			Price:       float64(i*1000 + 5000), // Random-ish price
			Stock:       100,
		}

		if err := store.Item.Create(ctx, item); err != nil {
			log.Printf("Failed to create item %d: %v", i, err)
		}
	}
	fmt.Println("Created 50 dummy items.")
}
