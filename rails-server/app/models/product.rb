class Product < ApplicationRecord
  self.table_name = 'products'

  has_many :order_items, dependent: :destroy
  has_many :orders, through: :order_items

  validates :sku, presence: true, uniqueness: true
  validates :name, presence: true

  # ActiveRecord automatically handles all 18 columns
end
