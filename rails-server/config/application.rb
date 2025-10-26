require_relative 'boot'

require 'rails'
require 'active_model/railtie'
require 'active_record/railtie'
require 'action_controller/railtie'

Bundler.require(*Rails.groups)

module BenchmarkApi
  class Application < Rails::Application
    config.load_defaults 8.0
    config.api_only = true

    # Database configuration
    config.active_record.schema_format = :sql

    # CORS configuration
    config.middleware.insert_before 0, Rack::Cors do
      allow do
        origins '*'
        resource '*', headers: :any, methods: [:get, :post, :put, :delete, :options]
      end
    end

    # Eager load application classes
    config.eager_load = true
  end
end
