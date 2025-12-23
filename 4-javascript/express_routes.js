/**
 * Express.js Routes - Payments Domain
 * Demonstrates all Express route patterns supported by API Asset Discovery
 */

const express = require('express');
const app = express();
const router = express.Router();

// Pattern 1: app.get() direct route
app.get('/payments', (req, res) => {
    res.json([]);
});

// Pattern 2: app.post() direct route
app.post('/payments', (req, res) => {
    res.status(201).json({});
});

// Pattern 3: Path parameters
app.get('/payments/:id', (req, res) => {
    res.json({});
});

// Pattern 4: app.put() decorator
app.put('/payments/:id', (req, res) => {
    res.json({});
});

// Pattern 5: app.delete() decorator
app.delete('/payments/:id', (req, res) => {
    res.status(204).send();
});

// Pattern 6: Router-based routes
router.get('/transactions', (req, res) => {
    res.json([]);
});

router.post('/transactions', (req, res) => {
    res.status(201).json({});
});

// Mount router
app.use('/payments', router);

module.exports = app;
