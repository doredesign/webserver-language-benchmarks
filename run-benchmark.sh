#!/bin/bash

set -e

echo "╔═════════════════════════════════════════════════════════════════╗"
echo "║   Rust vs Go vs Rails vs Node - Benchmark Quick Start Script   ║"
echo "╚═════════════════════════════════════════════════════════════════╝"
echo ""

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker and try again."
    exit 1
fi

echo "✓ Docker is running"
echo ""

# Start services
echo "Starting services..."
docker-compose down -v 2>/dev/null || true
docker-compose up -d --build

echo ""
echo "Waiting for services to be ready..."

# Wait for Rust server
for i in {1..30}; do
    if curl -s http://localhost:8080/health > /dev/null 2>&1; then
        echo "✓ Rust server ready (port 8080)"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "❌ Rust server failed to start"
        docker-compose logs rust-server
        exit 1
    fi
    sleep 1
done

# Wait for Go server
for i in {1..30}; do
    if curl -s http://localhost:8081/health > /dev/null 2>&1; then
        echo "✓ Go server ready (port 8081)"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "❌ Go server failed to start"
        docker-compose logs go-server
        exit 1
    fi
    sleep 1
done

# Wait for Rails server
for i in {1..30}; do
    if curl -s http://localhost:8082/health > /dev/null 2>&1; then
        echo "✓ Rails server ready (port 8082)"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "❌ Rails server failed to start"
        docker-compose logs rails-server
        exit 1
    fi
    sleep 1
done

# Wait for Node server
for i in {1..30}; do
    if curl -s http://localhost:8083/health > /dev/null 2>&1; then
        echo "✓ Node server ready (port 8083)"
        break
    fi
    if [ $i -eq 30 ]; then
        echo "❌ Node server failed to start"
        docker-compose logs node-server
        exit 1
    fi
    sleep 1
done

echo ""
echo "Building benchmark tool..."
cd benchmark
go mod download 2>/dev/null || true
go build -o bench

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Starting benchmarks..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

./bench "$@"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "Benchmark complete!"
echo ""
echo "To run again: cd benchmark && ./bench"
echo "To stop services: docker-compose down"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
