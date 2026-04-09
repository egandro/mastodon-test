const http = require('http');

const INSTANCE_URL = process.env.INSTANCE_URL || 'http://localhost:3000';
const ACCESS_TOKEN = process.env.ACCESS_TOKEN;

if (!ACCESS_TOKEN) {
  console.error('Error: ACCESS_TOKEN environment variable not set');
  console.error('Run: export ACCESS_TOKEN=<your-access-token>');
  process.exit(1);
}

const [hostname, port] = INSTANCE_URL.replace('http://', '').split(':');
const actualPort = port || 80;

const postData = JSON.stringify({ status: 'hello world' });

const options = {
  hostname,
  port: actualPort,
  path: '/api/v1/statuses',
  method: 'POST',
  headers: {
    'Authorization': `Bearer ${ACCESS_TOKEN}`,
    'Content-Type': 'application/json',
    'Content-Length': Buffer.byteLength(postData)
  }
};

const req = http.request(options, (res) => {
  let data = '';
  res.on('data', (chunk) => data += chunk);
  res.on('end', () => {
    if (res.statusCode >= 200 && res.statusCode < 300) {
      const result = JSON.parse(data);
      console.log('Posted successfully!');
      console.log('Status URL:', result.url);
    } else {
      console.error('Error:', data);
      process.exit(1);
    }
  });
});

req.on('error', (err) => {
  console.error('Request failed:', err.message);
  process.exit(1);
});

req.write(postData);
req.end();
