package main

import (
	"fmt"
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/venkat-p29/gatorcli/internal/database"
)

func handlerFollowFeed(st *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("Usage: %s <url>", cmd.name)
	}
	url := cmd.args[0]

	feed, err := st.db.GetFeedByURL(context.Background(), url) 
	if err != nil {
		return err
	}

	feedFollowParams := database.CreateFeedFollowParams {
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}
	feedFollow, err := st.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return err
	}

	fmt.Printf("Following the feed: %s\n", url)
	fmt.Printf("* Feed: %s\n", feedFollow.FeedName)
	fmt.Printf("* User: %s\n", feedFollow.UserName)
	return nil
}

func handlerFollowing(st *state, cmd command, user database.User) error {
	feeds, err := st.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error getting feeds followed by current user: %w", err)
	}

	fmt.Println("Getting the feeds...")
	if len(feeds) == 0 {
		fmt.Println("No feeds followed.")
		return nil
	}

	for i, feed := range feeds {
		fmt.Printf("\nFeed %d\n", i + 1)
		fmt.Printf("* Feed: %s\n", feed.FeedName)
		fmt.Printf("* User: %s\n", feed.UserName)
	}
	return nil
}

func handlerUnfollowFeed(st *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("Usage: %s <url>", cmd.name)
	}

	url := cmd.args[0]
	feed, err := st.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return err
	}
	
	deleteErr := st.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams {
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if deleteErr != nil {
		return fmt.Errorf("error deleting feed follow record: %w", deleteErr)
	}

	fmt.Printf("Unfollowed the feed: %v\n", feed.Url)
	return nil
}

