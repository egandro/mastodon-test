package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/mattn/go-mastodon"
)

func main() {
	instanceURL := os.Getenv("INSTANCE_URL")
	if instanceURL == "" {
		instanceURL = "http://localhost:3000"
	}
	accessToken := os.Getenv("MASTODON_ACCESS_TOKEN")
	if accessToken == "" {
		fmt.Fprintln(os.Stderr, "Error: MASTODON_ACCESS_TOKEN environment variable not set")
		fmt.Fprintln(os.Stderr, "Run: export MASTODON_ACCESS_TOKEN=<your-access-token>")
		os.Exit(1)
	}

	client := mastodon.NewClient(&mastodon.Config{
		Server:      instanceURL,
		AccessToken: accessToken,
	})

	toot := &mastodon.Toot{
		Status: "hello world",
	}

	status, err := client.PostStatus(context.Background(), toot)
	if err != nil {
		log.Fatalf("Failed to post: %v", err)
	}

	fmt.Println("Posted successfully!")
	fmt.Println("Status URL:", status.URL)
}
