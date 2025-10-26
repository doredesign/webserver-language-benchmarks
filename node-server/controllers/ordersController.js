const { User, Product, Order, OrderItem } = require('../models');
const sequelize = require('../config/database');

// POST /orders
exports.create = async (req, res) => {
  const transaction = await sequelize.transaction();

  try {
    const { user_email, order_number, status, payment_status, payment_method,
            shipping_address, billing_address, items } = req.body;

    // 1. Look up user by email
    const user = await User.findOne({
      where: { email: user_email },
      transaction
    });

    if (!user) {
      await transaction.rollback();
      return res.status(400).json({ error: `User not found: ${user_email}` });
    }

    // 2. Look up products and calculate totals
    let subtotal = 0.0;
    const productItems = [];

    for (const item of items) {
      const product = await Product.findOne({
        where: { sku: item.product_sku },
        transaction
      });

      if (!product) {
        await transaction.rollback();
        return res.status(400).json({ error: `Product not found: ${item.product_sku}` });
      }

      const price = parseFloat(product.price);
      productItems.push({
        product_id: product.id,
        quantity: item.quantity,
        price: price
      });
      subtotal += price * item.quantity;
    }

    // 3. Calculate tax and total
    const taxRate = 0.085;  // 8.5%
    const taxAmount = subtotal * taxRate;
    const shippingCost = 9.95;
    const discountAmount = 0.0;
    const totalAmount = subtotal + taxAmount + shippingCost - discountAmount;

    // 4. Create order
    const order = await Order.create({
      user_id: user.id,
      order_number,
      status,
      payment_status,
      payment_method,
      subtotal,
      tax_amount: taxAmount,
      shipping_cost: shippingCost,
      discount_amount: discountAmount,
      total_amount: totalAmount,
      currency: 'USD',
      shipping_address,
      billing_address,
      ordered_at: new Date()
    }, { transaction });

    // 5. Create order items
    for (const item of productItems) {
      const itemSubtotal = item.price * item.quantity;
      await OrderItem.create({
        order_id: order.id,
        product_id: item.product_id,
        quantity: item.quantity,
        unit_price: item.price,
        tax_rate: taxRate,
        discount_amount: 0.0,
        subtotal: itemSubtotal
      }, { transaction });
    }

    await transaction.commit();

    res.status(201).json(order);
  } catch (error) {
    await transaction.rollback();
    res.status(500).json({ error: error.message });
  }
};
