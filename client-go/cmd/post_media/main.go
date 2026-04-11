package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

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

	mediaSource := "https://picsum.photos/800/600.jpg"
	if len(os.Args) > 1 && os.Args[1] != "" {
		mediaSource = os.Args[1]
	}

	client := mastodon.NewClient(&mastodon.Config{
		Server:      instanceURL,
		AccessToken: accessToken,
	})

	ctx := context.Background()

	var reader io.Reader
	var err error

	if strings.HasPrefix(mediaSource, "http://") || strings.HasPrefix(mediaSource, "https://") {
		fmt.Println("Downloading media...")
		resp, err := http.Get(mediaSource)
		if err != nil {
			log.Fatalf("Failed to download media: %v", err)
		}
		defer resp.Body.Close()
		reader = resp.Body
	} else {
		f, err := os.Open(mediaSource)
		if err != nil {
			log.Fatalf("Failed to open file: %v", err)
		}
		defer f.Close()
		reader = f
	}

	fmt.Println("Uploading media...")
	attachment, err := client.UploadMediaFromReader(ctx, reader)
	if err != nil {
		log.Fatalf("Failed to upload media: %v", err)
	}

	statusText := mediaSource
	if !strings.HasPrefix(mediaSource, "http") {
		statusText = "check out this media!"
	}

	fmt.Println("Posting status with media...")
	status, err := client.PostStatus(ctx, &mastodon.Toot{
		Status:   statusText,
		MediaIDs: []mastodon.ID{attachment.ID},
	})
	if err != nil {
		log.Fatalf("Failed to post: %v", err)
	}

	fmt.Println("Posted successfully!")
	fmt.Println("Status URL:", status.URL)
}
