package main

import (
	"fmt"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/venkat-p29/gatorcli/internal/database"
)

func handlerAddFeed(st *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("Usage: %s <name> <url>\n", cmd.name)
	}

	printUser(user)

	feedParams := database.CreateFeedParams {
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],	
		Url:       cmd.args[1],
		UserID:    user.ID,
	}	
	feed, err := st.db.CreateFeed(context.Background(), feedParams)	
	if err != nil {
		return fmt.Errorf("error getting feed: %w\n", err)
	}

	_, err = st.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams {
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed follow record: %w", err)
	}

	printFeed(feed)
	return nil
}

func printFeed(feed database.Feed) {
	fmt.Printf("\n--- Feed ----\n")

	fmt.Printf("* ID:         %v\n", feed.ID)
	fmt.Printf("* CreatedAt:  %v\n", feed.CreatedAt)
	fmt.Printf("* UpdatedAt:  %v\n", feed.UpdatedAt)
	fmt.Printf("* Name:       %v\n", feed.Name)
	fmt.Printf("* URL:        %v\n", feed.Url)
	fmt.Printf("* UserID:     %v\n", feed.UserID)
}

func handlerListFeeds(st *state, cmd command) error {
	feeds, err := st.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error getting feeds: %w\n", err)
	}

	fmt.Println("Getting the feeds...")
	if len(feeds) == 0 {
		fmt.Println("No feeds found.")
		return nil
	}
	
	for i, feed := range feeds {
		fmt.Printf("\nFeed %d:\n", i + 1)
		user, err := st.db.GetUserByID(context.Background(), feed.UserID) 
		if err != nil {
			fmt.Printf("error getting user that created the feed: %v\n", err)
		}
		fmt.Printf("* Name: %v\n", feed.Name)
		fmt.Printf("* URL:  %v\n", feed.Url)
		fmt.Printf("* User: %v\n", user.Name)
	}	
	return nil
}

