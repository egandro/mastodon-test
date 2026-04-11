# Mastodon Client

JavaScript clients to post to Mastodon using the REST API.

## Setup

```bash
npm install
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

### post.cjs — Post text (zero dependencies)

```bash
MASTODON_ACCESS_TOKEN=<token> node post.cjs
```

Uses raw `http` module, no `npm install` needed.

### post_with_lib.js — Post text (masto library)

```bash
MASTODON_ACCESS_TOKEN=<token> node post_with_lib.js
```

Uses the `masto` npm library.

### post_media.js — Post with image or video

```bash
# Random image from picsum.photos
MASTODON_ACCESS_TOKEN=<token> node post_media.js

# Custom image URL
MASTODON_ACCESS_TOKEN=<token> node post_media.js https://picsum.photos/800/600.jpg

# Local file
MASTODON_ACCESS_TOKEN=<token> node post_media.js /path/to/photo.jpg
```

Uses the `masto` library. Detects MIME type from file magic bytes. Accepts an optional media URL or local file path as argument. Defaults to a random image from `https://picsum.photos/800/600.jpg`.

### post_extended.js — Post with idempotency key and hidden GUID

```bash
MASTODON_ACCESS_TOKEN=<token> node post_extended.js <text-key>
```

Uses the `masto` library. Takes a required text-key argument (e.g. a SHA256 checksum). Sets `Idempotency-Key` header to prevent duplicate posts and `spoiler_text` to `item-guid: <text-key>` for reference. Running with the same key twice returns the same post without creating a duplicate.

### post_dummy_item.js — Post with hidden item GUID

```bash
MASTODON_ACCESS_TOKEN=<token> node post_dummy_item.js
```

### list_posts.js — List recent posts from a user

```bash
MASTODON_ACCESS_TOKEN=<token> node list_posts.js @alice
```

Outputs JSON to stdout with all posts from the last 48 hours. Each post includes `id`, `content` (raw HTML), and `createdAt`. If a post has a `spoilerText`, it is included as well.