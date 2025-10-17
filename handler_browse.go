package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/venkat-p29/gatorcli/internal/database"
)

func handlerBrowse(st *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) == 1 {
		if specifiedLimit, err := strconv.Atoi(cmd.args[0]); err == nil {
			limit = specifiedLimit
		} else {
			return fmt.Errorf("invalid limit: %w", err)
		}
	}

	posts, err := st.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams {
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts for user: %w", err)
	}

	fmt.Printf("Found %d posts for user %s:\n\n", len(posts), user.Name)
	fmt.Println("---------------------------------------------")
	for _, post := range posts {
		fmt.Printf("Feed:  %s\n", post.FeedName)
		fmt.Printf("Date:  %s\n", post.PublishedAt.Time.Format(time.DateTime))
		fmt.Printf("Title: %s\n\n", post.Title)
		fmt.Printf("    %v\n\n", post.Description.String)
		fmt.Printf("Link:  %s\n", post.Url)
		fmt.Println("\n---------------------------------------------")
	}
	return nil
}
