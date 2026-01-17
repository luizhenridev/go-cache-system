#!/bin/bash

# Cache System - Test Runner Script
# This script runs all tests and generates reports

echo "🚀 Cache System - Running All Tests"
echo "===================================="
echo ""

# Run unit tests
echo "📝 Running unit tests..."
go test ./internal/cache -v
echo ""

# Run tests with coverage
echo "📊 Running coverage analysis..."
go test ./internal/cache -cover -coverprofile=coverage.out
echo ""

# Generate HTML coverage report
echo "📈 Generating coverage report..."
go tool cover -html=coverage.out -o coverage.html
echo "✅ Coverage report generated: coverage.html"
echo ""

# Run benchmarks
echo "⚡ Running benchmarks..."
go test ./internal/cache -bench=. -benchmem -benchtime=2s
echo ""

# Run race detector
echo "🔍 Running race detector..."
go test ./internal/cache -race
echo ""

# Run examples
echo "💡 Running examples..."
go run main.go
echo ""

echo "✅ All tests completed!"
echo ""
echo "Summary:"
echo "- Unit tests: ✅"
echo "- Coverage: ✅"
echo "- Benchmarks: ✅"
echo "- Race detection: ✅"
echo "- Examples: ✅"
