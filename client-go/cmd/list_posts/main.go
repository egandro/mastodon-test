package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mattn/go-mastodon"
)

type postOutput struct {
	ID          mastodon.ID `json:"id"`
	Content     string      `json:"content"`
	CreatedAt   time.Time   `json:"createdAt"`
	SpoilerText string      `json:"spoilerText,omitempty"`
}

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

	username := ""
	if len(os.Args) > 1 {
		username = os.Args[1]
	}
	if username == "" {
		fmt.Fprintln(os.Stderr, "Usage: ./list_posts <username>")
		fmt.Fprintln(os.Stderr, "Example: ./list_posts @alice")
		os.Exit(1)
	}

	acct := strings.TrimPrefix(username, "@")

	client := mastodon.NewClient(&mastodon.Config{
		Server:      instanceURL,
		AccessToken: accessToken,
	})

	ctx := context.Background()

	account, err := client.AccountLookup(ctx, acct)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to lookup account: %v\n", err)
		os.Exit(1)
	}

	cutoff := time.Now().Add(-48 * time.Hour)
	var posts []postOutput
	pg := &mastodon.Pagination{Limit: 40}

	for status, err := range client.AccountStatuses(ctx, account.ID, pg) {
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching statuses: %v\n", err)
			os.Exit(1)
		}

		if status.CreatedAt.Before(cutoff) {
			break
		}

		p := postOutput{
			ID:        status.ID,
			Content:   status.Content,
			CreatedAt: status.CreatedAt,
		}
		if strings.TrimSpace(status.SpoilerText) != "" {
			p.SpoilerText = status.SpoilerText
		}

		posts = append(posts, p)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(posts); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to encode JSON: %v\n", err)
		os.Exit(1)
	}
}
