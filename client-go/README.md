# Mastodon Client (Go)

Go clients to post to Mastodon using the REST API via [mattn/go-mastodon](https://github.com/mattn/go-mastodon).

## Setup

```bash
make build
```

Set environment variables:

```bash
export INSTANCE_URL=http://localhost:3000
export MASTODON_ACCESS_TOKEN=<your-token>
```

Get a token with:

```bash
make create-token LOGIN=alice
```

## Scripts

### post — Post text

```bash
MASTODON_ACCESS_TOKEN=<token> ./post
```

Posts "hello world" to the timeline.

### post_extended — Post with idempotency key and hidden GUID

```bash
MASTODON_ACCESS_TOKEN=<token> ./post_extended <text-key>
```

Takes a required text-key argument (e.g. a SHA256 checksum). Sets `spoiler_text` to `item-guid: <text-key>` for reference. Running with the same key twice returns the same post without creating a duplicate.

### post_media — Post with image or video

```bash
# Random image from picsum.photos
MASTODON_ACCESS_TOKEN=<token> ./post_media

# Custom image URL
MASTODON_ACCESS_TOKEN=<token> ./post_media https://picsum.photos/800/600.jpg

# Local file
MASTODON_ACCESS_TOKEN=<token> ./post_media /path/to/photo.jpg
```

Detects MIME type from file. Accepts an optional media URL or local file path as argument. Defaults to a random image from `https://picsum.photos/800/600.jpg`.

### post_dummy_item — Post with hidden item GUID

```bash
MASTODON_ACCESS_TOKEN=<token> ./post_dummy_item
```

### list_posts — List recent posts from a user

```bash
MASTODON_ACCESS_TOKEN=<token> ./list_posts @alice
```

Outputs JSON to stdout with all posts from the last 48 hours. Each post includes `id`, `content` (raw HTML), and `createdAt`. If a post has a `spoilerText`, it is included as well.
