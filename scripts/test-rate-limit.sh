#!/bin/bash

# Rate Limit Test Script
# This script tests the rate limiting functionality of the auth-go service

echo "🧪 Testing Rate Limiting Functionality"
echo "======================================="

# Configuration
BASE_URL="http://localhost:8000"
ENDPOINT="/health"
TEST_REQUESTS=15  # More than the default limit to trigger rate limiting

echo "📋 Test Configuration:"
echo "  - Base URL: $BASE_URL"
echo "  - Endpoint: $ENDPOINT"
echo "  - Test Requests: $TEST_REQUESTS"
echo ""

echo "🚀 Making $TEST_REQUESTS requests to test rate limiting..."
echo ""

# Counter for successful and rate-limited requests
SUCCESS_COUNT=0
RATE_LIMITED_COUNT=0

for i in $(seq 1 $TEST_REQUESTS); do
    # Make request and capture HTTP status code
    HTTP_CODE=$(curl -w "%{http_code}" -o /dev/null -s "$BASE_URL$ENDPOINT")
    
    if [ "$HTTP_CODE" = "200" ]; then
        echo "✅ Request $i: Success (HTTP $HTTP_CODE)"
        SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
    elif [ "$HTTP_CODE" = "429" ]; then
        echo "🚫 Request $i: Rate Limited (HTTP $HTTP_CODE)"
        RATE_LIMITED_COUNT=$((RATE_LIMITED_COUNT + 1))
    else
        echo "❌ Request $i: Unexpected response (HTTP $HTTP_CODE)"
    fi
    
    # Small delay between requests
    sleep 0.1
done

echo ""
echo "📊 Test Results:"
echo "  - Successful requests: $SUCCESS_COUNT"
echo "  - Rate limited requests: $RATE_LIMITED_COUNT"
echo "  - Total requests: $TEST_REQUESTS"

if [ $RATE_LIMITED_COUNT -gt 0 ]; then
    echo ""
    echo "✅ Rate limiting is working correctly!"
    echo "   Some requests were properly rejected with HTTP 429."
else
    echo ""
    echo "⚠️  Rate limiting may not be working as expected."
    echo "   All requests succeeded. Check your configuration."
fi

echo ""
echo "💡 To test more thoroughly:"
echo "   - Adjust RATE_LIMIT_REQUESTS and RATE_LIMIT_WINDOW in .env"
echo "   - Restart the server and run this script again"
echo "   - Try with different endpoints: /api/v1/auth/signup, etc."