import { createRestAPIClient } from 'masto';

const INSTANCE_URL = process.env.INSTANCE_URL || 'http://localhost:3000';
const MASTODON_ACCESS_TOKEN = process.env.MASTODON_ACCESS_TOKEN;
const textKey = process.argv[2];

if (!MASTODON_ACCESS_TOKEN) {
  console.error('Error: MASTODON_ACCESS_TOKEN environment variable not set');
  console.error('Run: export MASTODON_ACCESS_TOKEN=<your-access-token>');
  process.exit(1);
}

if (!textKey) {
  console.error('Error: text key argument required');
  console.error('Usage: node post_extended.js <text-key>');
  process.exit(1);
}

const masto = createRestAPIClient({
  url: INSTANCE_URL,
  accessToken: MASTODON_ACCESS_TOKEN,
});

const status = await masto.v1.statuses.create(
  {
    status: 'hello world',
    spoiler_text: `item-guid: ${textKey}`,
  },
  {
    requestInit: {
      headers: { 'Idempotency-Key': textKey },
    },
  },
);

console.log('Posted successfully!');
console.log('Status URL:', status.url);
console.log('Status ID:', status.id);