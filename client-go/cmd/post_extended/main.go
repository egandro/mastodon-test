package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"client-go/internal/idempotency"

	mastodon "github.com/mattn/go-mastodon"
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

	textKey := os.Args[1:]
	if len(textKey) == 0 || textKey[0] == "" {
		fmt.Fprintln(os.Stderr, "Error: text key argument required")
		fmt.Fprintln(os.Stderr, "Usage: ./post_extended <text-key>")
		os.Exit(1)
	}

	client := mastodon.NewClient(&mastodon.Config{
		Server:      instanceURL,
		AccessToken: accessToken,
	})
	client.Transport = &idempotency.Transport{Inner: client.Transport}

	toot := &mastodon.Toot{
		Status:      "hello world",
		SpoilerText: fmt.Sprintf("item-guid: %s", textKey[0]),
	}

	ctx := idempotency.WithKey(context.Background(), textKey[0])
	status, err := client.PostStatus(ctx, toot)
	if err != nil {
		log.Fatalf("Failed to post: %v", err)
	}

	fmt.Println("Posted successfully!")
	fmt.Println("Status URL:", status.URL)
	fmt.Println("Status ID:", status.ID)
}
