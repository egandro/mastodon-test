import { createRestAPIClient } from 'masto';
import { readFile } from 'node:fs/promises';
import { createWriteStream, writeFileSync, unlinkSync } from 'node:fs';
import { basename } from 'node:path';
import { get } from 'node:https';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const INSTANCE_URL = process.env.INSTANCE_URL || 'http://localhost:3000';
const MASTODON_ACCESS_TOKEN = process.env.MASTODON_ACCESS_TOKEN;

if (!MASTODON_ACCESS_TOKEN) {
  console.error('Error: MASTODON_ACCESS_TOKEN environment variable not set');
  console.error('Run: export MASTODON_ACCESS_TOKEN=<your-access-token>');
  process.exit(1);
}

const imageSource = process.argv[2] || 'https://picsum.photos/800/600.jpg';

const masto = createRestAPIClient({
  url: INSTANCE_URL,
  accessToken: MASTODON_ACCESS_TOKEN,
});

async function download(url) {
  const tmpPath = join(tmpdir(), `mastodon-upload-${Date.now()}.jpg`);
  return new Promise((resolve, reject) => {
    get(url, (res) => {
      if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
        download(res.headers.location).then(resolve).catch(reject);
        return;
      }
      const stream = createWriteStream(tmpPath);
      res.pipe(stream);
      stream.on('finish', () => resolve(tmpPath));
      stream.on('error', reject);
    }).on('error', reject);
  });
}

let filePath;

if (imageSource.startsWith('http://') || imageSource.startsWith('https://')) {
  console.log('Downloading image...');
  filePath = await download(imageSource);
} else {
  filePath = imageSource;
}

console.log('Uploading image...');
const buffer = await readFile(filePath);
const fileName = basename(filePath);

const attachment = await masto.v2.media.create({
  file: new Blob([buffer], { type: 'image/jpeg' }),
  filename: fileName,
  description: 'This is a random image',
});

if (filePath !== imageSource) {
  try { unlinkSync(filePath); } catch { }
}

console.log('Posting status with image...');
const status = await masto.v1.statuses.create({
  status: imageSource.startsWith('http') ? imageSource : 'check out this image!',
  mediaIds: [attachment.id],
});

console.log('Posted successfully!');
console.log('Status URL:', status.url);
process.exit(0);
