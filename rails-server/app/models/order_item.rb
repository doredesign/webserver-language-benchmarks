class OrderItem < ApplicationRecord
  self.table_name = 'order_items'

  belongs_to :order
  belongs_to :product

  validates :order_id, presence: true
  validates :product_id, presence: true
  validates :quantity, presence: true

  # ActiveRecord automatically handles all columns
end
