package main

import (
	"fmt"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/venkat-p29/gatorcli/internal/database"
)

func handlerLogin(st *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("No username provided") 
	}

	username := cmd.args[0]
	user, err := st.db.GetUser(context.Background(), username)
	if err != nil {
		return fmt.Errorf("couldn't find user: %w", err)
	}

	if err := st.cfg.SetUser(user.Name); err != nil {
		return fmt.Errorf("couldn't set as current user: %w", err)
	}

	fmt.Printf("Logged in as %s\n", username)
	return nil
}

func handlerRegister(st *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("No username provided") 
	}

	username   := cmd.args[0]
	userParams := database.CreateUserParams {
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	}

	user, err := st.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return fmt.Errorf("couldn't create user: %w", err)
	}

	if err := st.cfg.SetUser(user.Name); err != nil {
		return fmt.Errorf("couldn't set as current user: %w", err)
	}

	fmt.Printf("User `%s` has been created\n", user.Name)
	printUser(user)
	return nil
}

func printUser(user database.User) {
	fmt.Printf("\n--- User ---\n")
	fmt.Printf(" * ID:      %v\n", user.ID)
	fmt.Printf(" * Name:    %v\n", user.Name)
}

func handlerListUsers(st *state, cmd command) error {
	users, err := st.db.GetUsers(context.Background())	
	if err != nil {
		return fmt.Errorf("unable to list users: %w", err)
	}

	for _, u := range users {
		if u.Name == st.cfg.CurrentUser {
			fmt.Printf("* %s (current)\n", u.Name)
		} else {
			fmt.Printf("* %s\n", u.Name)
		}
	}
	return nil
}
