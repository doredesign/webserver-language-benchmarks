const express = require('express');
const router = express.Router();

const usersController = require('../controllers/usersController');
const ordersController = require('../controllers/ordersController');
const benchController = require('../controllers/benchController');

// Health check
router.get('/health', (req, res) => {
  res.json({ status: 'ok' });
});

// Users CRUD
router.get('/users', usersController.index);
router.get('/users/:id', usersController.show);
router.post('/users', usersController.create);
router.put('/users/:id', usersController.update);
router.delete('/users/:id', usersController.destroy);

// Orders
router.post('/orders', ordersController.create);

// Benchmarks
router.post('/bench/cpu', benchController.cpu);
router.post('/bench/memory', benchController.memory);
router.post('/bench/io', benchController.io);
router.post('/bench/mixed', benchController.mixed);
router.post('/bench/mixed-parallel', benchController.mixedParallel);

module.exports = router;
