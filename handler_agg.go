package main

import (
	"context"
	"fmt"
	"log"
	"time"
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
		fmt.Println("--- Found post ---")
		fmt.Printf("* Title: %s\n", item.Title)
		fmt.Printf("* URL:   %s\n", item.Link)
	}
	log.Printf("Feed %s collected, %v posts found", feed.Name, len(rss.Channel.Item))
}
