class Order < ApplicationRecord
  self.table_name = 'orders'

  belongs_to :user
  has_many :order_items, dependent: :destroy

  validates :user_id, presence: true
  validates :order_number, presence: true, uniqueness: true
  validates :status, presence: true
  validates :payment_status, presence: true

  # ActiveRecord automatically handles all 20 columns
end
