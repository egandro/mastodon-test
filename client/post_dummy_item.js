import { createHash } from 'node:crypto';
import { createRestAPIClient } from 'masto';

const INSTANCE_URL = process.env.INSTANCE_URL || 'http://localhost:3000';
const MASTODON_ACCESS_TOKEN = process.env.MASTODON_ACCESS_TOKEN;
const dryRun = process.argv.includes('--dry-run');

if (!MASTODON_ACCESS_TOKEN) {
  console.error('Error: MASTODON_ACCESS_TOKEN environment variable not set');
  console.error('Run: export MASTODON_ACCESS_TOKEN=<your-access-token>');
  process.exit(1);
}

const data = {
  guid: 'cd2eb0837c9b4c962c22d2ff8b5441b7b45805887f051d39bf133b583baf6860',
  title: 'Test Item2',
  description: 'This is a test item',
  pubDate: 'Thu, 10 Apr 2026 12:00:00 +0000',
  link: 'https://example.com/test-item',
};

const parts = [data.title, data.description].filter(v => v != null && v !== '');
const checksum = createHash('sha256').update(parts.join(' ').trim()).digest('hex');

function createStatus(data, checksum) {
  let lines = [];
  lines.push(`Title: ${data.title}`);
  lines.push(`Description: ${data.description}`);
  lines.push(`Published: ${data.pubDate}`);
  lines.push(`Link: ${data.link}`);
  lines.push(`GUID: ${data.guid}`);
  return lines.join('\n\n');
}

// no way to use html formating
function createSpoilerText(data, checksum) {
  return `${checksum}`;
}

if (dryRun) {
  console.log('--- Dry Run ---');
  console.log('Status:', createStatus(data, checksum));
  console.log('Spoiler:', createSpoilerText(data, checksum));
  console.log('Idempotency-Key:', checksum);
  process.exit(0);
}

const masto = createRestAPIClient({
  url: INSTANCE_URL,
  accessToken: MASTODON_ACCESS_TOKEN,
});

console.log('Idempotency-Key:', checksum);
const status = await masto.v1.statuses.create(
  {
    status: createStatus(data, checksum),
    spoiler_text: createSpoilerText(data, checksum),
  },
  {
    requestInit: {
      headers: { 'Idempotency-Key': checksum },
    },
  },
);

console.log('Posted successfully!');
console.log('Status URL:', status.url);
console.log('Status ID:', status.id);
console.log('Checksum:', checksum);