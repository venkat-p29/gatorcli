package main

import (
	"context"
	"strings"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/venkat-p29/gatorcli/internal/database"
)

func handlerAggregator(st *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: agg <time_between_reqs>")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("error parsing input time: %w", err)
	}
	log.Printf("Collecting feeds every %v...", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	// defer ticker.Stop()

	for {
		scrapeFeeds(st)
		<-ticker.C
	}
}

func scrapeFeeds(st *state) {
	feed, err := st.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Printf("error fetching next feed: %v", err)
		return
	}
	log.Println("Found a feed to fetch!")

	ff, err := st.db.MarkFeedFetched(context.Background(), feed.ID)
	if err != nil {
		log.Printf("error marking feed %s as fetched: %v", ff.Name, err)
		return
	}

	rss, err := fetchFeed(context.Background(), ff.Url)
	if err != nil {
		log.Printf("Couldn't collect feed %s: %v", ff.Name, err)
		return 
	}

	for _, item := range rss.Channel.Item {
		layout := "Mon, 02 Jan 2006 15:04:05 -0700"
		publishedAt := sql.NullTime{}

		if t, err := time.Parse(layout, item.PubDate); err == nil {
			publishedAt = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}

		_, err := st.db.CreatePost(context.Background(), database.CreatePostParams {
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			FeedID:    ff.ID,
			Title:     item.Title,
			Description: sql.NullString{
				String: item.Description,
				Valid:  true,
			},
			Url:         item.Link,
			PublishedAt: publishedAt,
		})
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
				continue
			}
			log.Printf("Couldn't create post: %v", err)
			continue
		}}
	log.Printf("Feed %s collected, %v posts found", feed.Name, len(rss.Channel.Item))
}
