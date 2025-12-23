/**
 * Express.js + TypeScript Routes - Reviews Domain
 * Demonstrates TypeScript Express patterns (same as JS patterns with types)
 */

import express, { Request, Response } from 'express';

const app = express();
const router = express.Router();

// Pattern 1: app.get() with TypeScript types
app.get('/reviews', (req: Request, res: Response) => {
    res.json([]);
});

// Pattern 2: app.post() with TypeScript
app.post('/reviews', (req: Request, res: Response) => {
    res.status(201).json({});
});

// Pattern 3: Path parameters with types
app.get('/reviews/:id', (req: Request, res: Response) => {
    const { id } = req.params;
    res.json({ id });
});

// Pattern 4: Router-based with types
router.patch('/comments', (req: Request, res: Response) => {
    res.json({});
});

app.use('/reviews', router);

export default app;
