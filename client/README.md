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


### post.js — Post text

```bash
MASTODON_ACCESS_TOKEN=<token> node post.js
```

Uses the `masto` npm library.

### post_image.js — Post with image

```bash
# Random image from picsum.photos
MASTODON_ACCESS_TOKEN=<token> node post_image.js

# Custom image URL
MASTODON_ACCESS_TOKEN=<token> node post_image.js https://picsum.photos/800/600.jpg

# Local file
MASTODON_ACCESS_TOKEN=<token> node post_image.js /path/to/image.jpg
```

Uses the `masto` library. Accepts an optional image URL or local file path as argument. Defaults to a random image from `https://picsum.photos/800/600.jpg`.
