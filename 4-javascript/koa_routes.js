/**
 * Koa.js Routes - Shipments Domain
 * Demonstrates all Koa route patterns supported by API Asset Discovery
 */

const Koa = require('koa');
const Router = require('@koa/router');

const app = new Koa();
const router = new Router();

// Pattern 1: router.get()
router.get('/shipments', (ctx) => {
    ctx.body = [];
});

// Pattern 2: router.post()
router.post('/shipments', (ctx) => {
    ctx.status = 201;
    ctx.body = {};
});

// Pattern 3: Path parameters
router.get('/shipments/:id', (ctx) => {
    ctx.body = {};
});

// Pattern 4: router.put()
router.put('/shipments/:id', (ctx) => {
    ctx.body = {};
});

// Pattern 5: router.delete()
router.delete('/shipments/:id', (ctx) => {
    ctx.status = 204;
});

// Pattern 6: Nested paths
router.get('/shipments/:id/tracking', (ctx) => {
    ctx.body = {};
});

app.use(router.routes());
app.use(router.allowedMethods());

module.exports = app;
