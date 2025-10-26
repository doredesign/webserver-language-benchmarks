Rails.application.routes.draw do
  # Health check
  get '/health', to: 'health#show'

  # User CRUD
  resources :users, only: [:index, :show, :create, :update, :destroy]

  # Orders
  resources :orders, only: [:create]

  # Benchmark endpoints
  scope :bench do
    post 'cpu', to: 'bench#cpu'
    post 'memory', to: 'bench#memory'
    post 'io', to: 'bench#io'
    post 'mixed', to: 'bench#mixed'
    post 'mixed-parallel', to: 'bench#mixed_parallel'
  end
end
