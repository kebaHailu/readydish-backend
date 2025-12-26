package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"

	"readydish-backend/initiator"
	"readydish-backend/internal/constants/model"
	"readydish-backend/pkgs/utils"

	"golang.org/x/term"
)

func main() {
	// Initialize the application
	app, err := initiator.New()
	if err != nil {
		fmt.Printf("Failed to initialize application: %v\n", err)
		os.Exit(1)
	}
	defer app.Close()

	// Get email
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter admin email: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading email: %v\n", err)
		os.Exit(1)
	}
	email = strings.TrimSpace(email)

	// Validate email
	if !utils.ValidateEmail(email) {
		fmt.Printf("Invalid email format: %s\n", email)
		os.Exit(1)
	}

	// Get password
	fmt.Print("Enter admin password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		fmt.Printf("Error reading password: %v\n", err)
		os.Exit(1)
	}
	password := string(passwordBytes)
	fmt.Println() // New line after password input

	if len(password) < 6 {
		fmt.Println("Password must be at least 6 characters")
		os.Exit(1)
	}

	// Get name (optional, default to email username)
	fmt.Print("Enter admin name (press Enter to use email as name): ")
	name, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading name: %v\n", err)
		os.Exit(1)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		// Extract username from email
		parts := strings.Split(email, "@")
		name = parts[0]
	}

	// Check if user already exists
	ctx := context.Background()

	existingUser, err := app.Persistance.User.GetByEmail(ctx, email)
	if err != nil {
		fmt.Printf("Error checking existing user: %v\n", err)
		os.Exit(1)
	}
	if existingUser != nil {
		fmt.Printf("User with email %s already exists. Updating to admin role...\n", email)

		// Update existing user to admin
		hashedPassword, err := utils.HashPassword(password)
		if err != nil {
			fmt.Printf("Error hashing password: %v\n", err)
			os.Exit(1)
		}

		if err := app.Persistance.User.UpdatePassword(ctx, existingUser.ID, hashedPassword); err != nil {
			fmt.Printf("Error updating password: %v\n", err)
			os.Exit(1)
		}

		// Update role to admin using direct SQL
		query := `UPDATE users SET role = 'admin', name = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
		_, err = app.Postgres.DB.Exec(ctx, query, name, existingUser.ID)
		if err != nil {
			fmt.Printf("Error updating user role: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✓ Successfully updated user %s to admin role\n", email)
		fmt.Printf("  Email: %s\n", email)
		fmt.Printf("  Name: %s\n", name)
		fmt.Printf("  Role: admin\n")
		fmt.Printf("  ID: %s\n", existingUser.ID)
		os.Exit(0)
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		fmt.Printf("Error hashing password: %v\n", err)
		os.Exit(1)
	}

	// Create admin user
	user := &model.User{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
		Role:     "admin",
	}

	if err := app.Persistance.User.Create(ctx, user); err != nil {
		fmt.Printf("Error creating admin user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Successfully created admin user:\n")
	fmt.Printf("  Email: %s\n", email)
	fmt.Printf("  Name: %s\n", name)
	fmt.Printf("  Role: admin\n")
	fmt.Printf("  ID: %s\n", user.ID)
}
