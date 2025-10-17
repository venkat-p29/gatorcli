package main

import (
	"os"
	"log"
	"context"
	"database/sql"

	_ "github.com/lib/pq"
	"github.com/venkat-p29/gatorcli/internal/config"
	"github.com/venkat-p29/gatorcli/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func main() {
	// Read arguments
	arg := os.Args
	if len(arg) < 2 {
		log.Fatal("Not enough arguments")
	}

	// Register commands
	cmd := command {
		name: arg[1],
		args: arg[2:],
	}
	cmds := commands {
		cmdHandler: make(map[string]func(*state, command) error),
	}
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerListUsers)
	cmds.register("agg", handlerAggregator)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollowFeed))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollowFeed))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	// Read config
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("Failed to read config file: %v\n", err)
	}

	// Update state
	dbURL := cfg.DBUrl
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	dbQueries := database.New(db)
	st := &state {
		cfg: &cfg,
		db:  dbQueries,
	}

	// Run handlers
	if err := cmds.run(st, cmd); err != nil {
		log.Fatal(err)
	}
}

func middlewareLoggedIn(handler func(st *state, cmd command, user database.User) error) func(*state, command) error {
	return func(st *state, cmd command) error {
		user, err := st.db.GetUser(context.Background(), st.cfg.CurrentUser)
		if err != nil {
			return err
		}
		return handler(st, cmd, user)
	}
}

