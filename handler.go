package main

import (
	"fmt"
	"context"
)

func handlerReset(st *state, cmd command) error {
	if err := st.db.DeleteUsers(context.Background()); err != nil {
		return fmt.Errorf("couldn't delete users: %w", err)
	}
	fmt.Println("Table `users` has been reset")
	return nil
}
