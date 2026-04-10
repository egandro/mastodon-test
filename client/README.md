# Mastodon Client

Simple JavaScript client to post to Mastodon using the REST API.

## Get an Access Token

1. Log into your instance: **http://localhost:3000**
2. Click your **avatar** (top right) → **Preferences**
3. Left sidebar → **Development**
4. Click **New Application**
5. Fill in:
   - **Application name**: `cli-client` (or whatever)
   - **Redirect URI**: `urn:ietf:wg:oauth:2.0:oob`
   - **Scopes**: check **write:statuses** (and **read** if you want)
6. Click **Submit**
7. Click on your newly created app
8. Copy the **Access Token**

## Setup

```bash
export INSTANCE_URL=http://localhost:3000
export MASTODON_ACCESS_TOKEN=your-token-here
```

## Post "hello world"

```bash
node post.js
```

Output:
```
Posted successfully!
Status URL: http://localhost:3000/@bob/1234567890
```

## Post custom message

Edit `post.js` and change the text:
```javascript
const postData = JSON.stringify({ status: 'your message here' });
```
