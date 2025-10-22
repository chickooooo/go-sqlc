package main

import (
	"context"
	"fmt"
	"log"

	db "github.com/chickooooo/go-sqlc/db/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Base context
	ctx := context.Background()

	// Connect to database
	dbURL := "postgres://postgres:postgres@localhost:5432/go_test"
	conn, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}
	defer conn.Close()

	// Initialize queries
	queries := db.New(conn)

	// Get all users
	users, err := queries.AllUsers(ctx)
	if err != nil {
		fmt.Println("Unable to get all users:", err)
	}
	fmt.Println("All users:", len(users))

	// Create user
	createUser := db.CreateUserParams{
		Username: "admin",
		Password: "admin123",
	}
	user, err := queries.CreateUser(ctx, createUser)
	if err != nil {
		fmt.Println("Unable to create user:", err)
	} else {
		fmt.Println("Created user:", *user)
	}

	// Update password
	updatePassword := db.UpdateUserPasswordParams{
		ID:       1,
		Password: "newPassword123",
	}
	count, err := queries.UpdateUserPassword(ctx, updatePassword)
	if err != nil {
		fmt.Println("Unable to update password:", err)
	} else {
		fmt.Println("Updated rows:", count)
	}

	// Delete user
	err = queries.DeleteUser(ctx, 1)
	if err != nil {
		fmt.Println("Unable to delete user:", err)
	}

	// Get all users
	users, err = queries.AllUsers(ctx)
	if err != nil {
		fmt.Println("Unable to get all users:", err)
	} else {
		fmt.Println("All users:", len(users))
	}
}
