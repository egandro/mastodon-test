import { createRestAPIClient } from 'masto';

const INSTANCE_URL = process.env.INSTANCE_URL || 'http://localhost:3000';
const MASTODON_ACCESS_TOKEN = process.env.MASTODON_ACCESS_TOKEN;

if (!MASTODON_ACCESS_TOKEN) {
  console.error('Error: MASTODON_ACCESS_TOKEN environment variable not set');
  console.error('Run: export MASTODON_ACCESS_TOKEN=<your-access-token>');
  process.exit(1);
}

const username = process.argv[2];

if (!username) {
  console.error('Usage: node list_posts.js <username>');
  console.error('Example: node list_posts.js @alice');
  process.exit(1);
}

const acct = username.startsWith('@') ? username.slice(1) : username;

const masto = createRestAPIClient({
  url: INSTANCE_URL,
  accessToken: MASTODON_ACCESS_TOKEN,
});

const account = await masto.v1.accounts.lookup({ acct });

// 48h
const cutoff = new Date(Date.now() - 48 * 60 * 60 * 1000);
const posts = [];

const paginator = masto.v1.accounts.$select(account.id).statuses.list({ limit: 40 });

for await (const batch of paginator) {
  let hitCutoff = false;

  for (const status of batch) {
    const createdAt = new Date(status.createdAt);

    if (createdAt < cutoff) {
      hitCutoff = true;
      break;
    }

    //    posts.push(status);

    const post = {
      id: status.id,
      content: status.content,
      createdAt: status.createdAt,
    };

    if (status.spoilerText && status.spoilerText.trim()) {
      post.spoilerText = status.spoilerText;
    }

    posts.push(post);
  }

  if (hitCutoff) break;
}

console.log(JSON.stringify(posts, null, 2));
