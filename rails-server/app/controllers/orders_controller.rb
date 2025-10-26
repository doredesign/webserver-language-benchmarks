class OrdersController < ApplicationController
  # POST /orders
  def create
    ActiveRecord::Base.transaction do
      # 1. Look up user by email
      user = User.find_by!(email: params[:user_email])

      # 2. Look up products and calculate totals
      subtotal = 0.0
      product_items = []

      params[:items].each do |item|
        product = Product.find_by!(sku: item[:product_sku])
        product_items << {
          product_id: product.id,
          quantity: item[:quantity],
          price: product.price.to_f
        }
        subtotal += product.price.to_f * item[:quantity]
      end

      # 3. Calculate tax and total
      tax_rate = 0.085  # 8.5%
      tax_amount = subtotal * tax_rate
      shipping_cost = 9.95
      discount_amount = 0.0
      total_amount = subtotal + tax_amount + shipping_cost - discount_amount

      # 4. Create order
      order = Order.create!(
        user_id: user.id,
        order_number: params[:order_number],
        status: params[:status],
        payment_status: params[:payment_status],
        payment_method: params[:payment_method],
        subtotal: subtotal,
        tax_amount: tax_amount,
        shipping_cost: shipping_cost,
        discount_amount: discount_amount,
        total_amount: total_amount,
        currency: 'USD',
        shipping_address: params[:shipping_address],
        billing_address: params[:billing_address],
        ordered_at: Time.current
      )

      # 5. Create order items
      product_items.each do |item|
        item_subtotal = item[:price] * item[:quantity]
        OrderItem.create!(
          order_id: order.id,
          product_id: item[:product_id],
          quantity: item[:quantity],
          unit_price: item[:price],
          tax_rate: tax_rate,
          discount_amount: 0.0,
          subtotal: item_subtotal
        )
      end

      render json: order, status: :created
    end
  rescue ActiveRecord::RecordNotFound => e
    render json: { error: "Not found: #{e.message}" }, status: :bad_request
  rescue ActiveRecord::RecordInvalid => e
    render json: { error: e.message }, status: :bad_request
  end
end
