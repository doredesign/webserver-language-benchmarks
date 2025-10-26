# Build stage
FROM ruby:3.3.0-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    build-base \
    postgresql-dev \
    tzdata

WORKDIR /app

# Copy Gemfile and install gems
COPY Gemfile ./
RUN gem install bundler && \
    bundle config set --local force_ruby_platform true && \
    bundle install --jobs 4 --retry 3

# Runtime stage
FROM ruby:3.3.0-alpine

# Install runtime dependencies
RUN apk add --no-cache \
    postgresql-client \
    tzdata \
    curl

WORKDIR /app

# Copy installed gems from builder
COPY --from=builder /usr/local/bundle /usr/local/bundle

# Copy application code
COPY . .

# Create tmp directories
RUN mkdir -p tmp/pids

# Set environment
ENV RAILS_ENV=production
ENV RAILS_LOG_TO_STDOUT=true
ENV RAILS_SERVE_STATIC_FILES=true
ENV SECRET_KEY_BASE=benchmark_secret_key_base_for_testing_only_do_not_use_in_real_production

EXPOSE 3000

CMD ["bundle", "exec", "puma", "-C", "config/puma.rb"]
