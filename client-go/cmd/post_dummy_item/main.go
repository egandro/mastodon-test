package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"strings"

	"client-go/internal/idempotency"

	mastodon "github.com/mattn/go-mastodon"
)

type itemData struct {
	GUID        string
	Title       string
	Description string
	PubDate     string
	Link        string
}

func main() {
	dryRun := false
	for _, arg := range os.Args[1:] {
		if arg == "--dry-run" {
			dryRun = true
		}
	}

	instanceURL := os.Getenv("INSTANCE_URL")
	if instanceURL == "" {
		instanceURL = "http://localhost:3000"
	}
	accessToken := os.Getenv("MASTODON_ACCESS_TOKEN")
	if accessToken == "" && !dryRun {
		fmt.Fprintln(os.Stderr, "Error: MASTODON_ACCESS_TOKEN environment variable not set")
		fmt.Fprintln(os.Stderr, "Run: export MASTODON_ACCESS_TOKEN=<your-access-token>")
		os.Exit(1)
	}

	data := itemData{
		GUID:        "cd2eb0837c9b4c962c22d2ff8b5441b7b45805887f051d39bf133b583baf6860",
		Title:       "Test Item3",
		Description: "This is a test item",
		PubDate:     "Thu, 10 Apr 2026 12:00:00 +0000",
		Link:        "https://example.com/test-item",
	}

	var parts []string
	if data.Title != "" {
		parts = append(parts, data.Title)
	}
	if data.Description != "" {
		parts = append(parts, data.Description)
	}
	checksum := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(parts, " "))))

	status := createStatus(data, checksum)

	if dryRun {
		fmt.Println("--- Dry Run ---")
		fmt.Println("Checksum:", checksum)
		fmt.Println("Status:", status)
		os.Exit(0)
	}

	client := mastodon.NewClient(&mastodon.Config{
		Server:      instanceURL,
		AccessToken: accessToken,
	})
	client.Transport = &idempotency.Transport{Inner: client.Transport}

	fmt.Println("Checksum:", checksum)
	ctx := idempotency.WithKey(context.Background(), checksum)
	result, err := client.PostStatus(ctx, &mastodon.Toot{
		Status: status,
	})
	if err != nil {
		log.Fatalf("Failed to post: %v", err)
	}

	fmt.Println("Status URL:", result.URL)
	fmt.Println("Status ID:", result.ID)
}

func createStatus(data itemData, checksum string) string {
	var lines []string
	lines = append(lines, fmt.Sprintf("Title: %s", data.Title))
	lines = append(lines, fmt.Sprintf("Description: %s", data.Description))
	lines = append(lines, fmt.Sprintf("Published: %s", data.PubDate))
	lines = append(lines, fmt.Sprintf("Link: %s", data.Link))
	lines = append(lines, "---")
	lines = append(lines, fmt.Sprintf("GUID: %s", data.GUID))
	lines = append(lines, fmt.Sprintf("Checksum: %s", checksum))
	return strings.Join(lines, "\n")
}
