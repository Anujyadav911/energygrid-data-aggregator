const express = require('express');
const bodyParser = require('body-parser');
const crypto = require('crypto');

const app = express();
const PORT = 3000;
const AUTH_TOKEN = 'interview_token_123';

app.use(bodyParser.json());

// State to track requests for rate limiting
let lastRequestTime = 0;

// Middleware for logging
app.use((req, res, next) => {
    console.log(`[${new Date().toISOString()}] ${req.method} ${req.url}`);
    next();
});

// Mock Data Generator
const generateDeviceData = (sn) => ({
    serial_number: sn,
    timestamp: Date.now(),
    power_output: Math.floor(Math.random() * 5000), // 0-5000 W
    temperature: (Math.random() * 40 + 20).toFixed(1), // 20.0-60.0 C
    status: Math.random() > 0.9 ? 'warning' : 'ok'
});

// POST /device/real/query
app.post('/device/real/query', (req, res) => {
    const currentTime = Date.now();

    // 1. Rate Limiting Check (Strict 1 req/sec ~ 950ms buffer)
    if (currentTime - lastRequestTime < 950) {
        console.warn(`Rate limit exceeded! Delta: ${currentTime - lastRequestTime}ms`);
        return res.status(429).json({ error: 'Too Many Requests' });
    }
    lastRequestTime = currentTime;

    // 2. Validate Headers
    const { timestamp, signature } = req.headers;
    if (!timestamp || !signature) {
        return res.status(401).json({ error: 'Missing timestamp or signature' });
    }

    // 3. Validate Signature
    const urlPath = '/device/real/query';
    const expectedSignature = crypto.createHash('md5')
        .update(urlPath + AUTH_TOKEN + timestamp)
        .digest('hex');

    if (signature !== expectedSignature) {
        return res.status(401).json({ error: 'Invalid Signature' });
    }

    // 4. Validate Batch Size
    const { sn_list } = req.body;
    if (!Array.isArray(sn_list) || sn_list.length === 0) {
        return res.status(400).json({ error: 'Invalid sn_list' });
    }
    if (sn_list.length > 10) {
        return res.status(400).json({ error: 'Batch size limit exceeded (max 10)' });
    }

    // 5. Generate Response
    const responseData = sn_list.map(sn => generateDeviceData(sn));

    // Simulate slight network delay
    setTimeout(() => {
        res.json(responseData);
    }, 50);
});

app.listen(PORT, () => {
    console.log(`   EnergyGrid Mock API running on port ${PORT}`);
    console.log(`   Constraints: 1 req/sec, Max 10 items/batch`);
    console.log(`   Base URL: http://localhost:${PORT}`);
});
