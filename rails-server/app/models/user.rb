class User < ApplicationRecord
  self.table_name = 'users'

  has_many :orders, dependent: :destroy

  validates :name, presence: true
  validates :email, presence: true

  # ActiveRecord automatically handles:
  # - id (UUID)
  # - name (String)
  # - email (String)
  # - bio (String, nullable)
  # - metadata (JSONB, nullable)
  # - created_at (DateTime)
  # - updated_at (DateTime)
end
