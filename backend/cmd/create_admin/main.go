package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/db"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	envPath := ".env"
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		envPath = filepath.Join("..", ".env")
	}
	if _, err := os.Stat(envPath); !os.IsNotExist(err) {
		if err := godotenv.Load(envPath); err != nil {
			log.Printf("warning: failed to load .env: %v", err)
		}
	}

	// Initialize DB
	db.InitDB()

	// Initialize secret for password hashing
	auth.InitSecretKey()

	// Admin user info
	email := "zhang@qq.com"
	password := "123123123"
	role := "admin"

	// Check if user exists
	var existingUser db.User
	result := db.DB.Where("email = ?", email).First(&existingUser)

	if result.Error == nil {
		// User exists, update
		fmt.Printf("User %s exists, updating...\n", email)
		hashedPassword, err := auth.HashPassword(password)
		if err != nil {
			log.Fatalf("Failed to hash password: %v", err)
		}

		err = db.DB.Model(&existingUser).Updates(map[string]interface{}{
			"password_hash": hashedPassword,
			"role":          role,
		}).Error
		if err != nil {
			log.Fatalf("Failed to update user: %v", err)
		}
		fmt.Printf("User %s updated successfully!\n", email)
		fmt.Printf("Current role: %s\n", existingUser.Role)
	} else {
		// Create new user
		fmt.Printf("Creating user %s...\n", email)
		hashedPassword, err := auth.HashPassword(password)
		if err != nil {
			log.Fatalf("Failed to hash password: %v", err)
		}

		user := &db.User{
			Email:         email,
			PasswordHash:  hashedPassword,
			Nickname:      "管理员",
			Credits:       10000,
			Status:        "active",
			EmailVerified: true,
			Role:          role,
			InviteCode:    db.GenerateInviteCode(),
		}

		if err := db.DB.Create(user).Error; err != nil {
			log.Fatalf("Failed to create user: %v", err)
		}
		fmt.Printf("User %s created successfully!\n", email)
	}

	// Verify the user is actually in the database and role is correct
	var verifyUser db.User
	if err := db.DB.Where("email = ?", email).First(&verifyUser).Error; err == nil {
		fmt.Println("\nFinal verification:")
		fmt.Printf("  Email: %s\n", verifyUser.Email)
		fmt.Printf("  Role: %s\n", verifyUser.Role)
		fmt.Printf("  Status: %s\n", verifyUser.Status)
		fmt.Printf("  ID: %d\n", verifyUser.ID)
	} else {
		log.Printf("WARNING: Could not verify user after operation: %v", err)
	}

	fmt.Println("\nAdmin login info:")
	fmt.Println("  Email: zhang@qq.com")
	fmt.Println("  Password: 123123123")
	fmt.Println("  Role: admin")
}
