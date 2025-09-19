# Rate Limiting Implementation

## Overview

The auth-go service implements rate limiting using a token bucket algorithm to prevent abuse and ensure fair usage of the API. The rate limiter is applied globally to all endpoints and tracks requests per IP address.

## Architecture

### Components

1. **RateLimiter**: Main struct that manages rate limiting
2. **Client**: Holds rate limit info for each client IP
3. **RateLimitMiddleware**: Gin middleware that enforces rate limits

### Files

- `internal/delivery/http/middleware/rate_limit.go` - Core rate limiting implementation
- `internal/delivery/http/router.go` - Integration with HTTP router
- `internal/config/config.go` - Configuration management

## How It Works

### Token Bucket Algorithm

The implementation uses Go's `golang.org/x/time/rate` package which implements a token bucket algorithm:

1. Each client IP gets its own rate limiter instance
2. Tokens are added to the bucket at a configured rate
3. Each request consumes one token
4. If no tokens are available, the request is rejected with HTTP 429

### Key Features

- **Per-IP Tracking**: Each client IP address gets its own rate limit bucket
- **Memory Management**: Automatically cleans up old client entries every minute
- **Thread Safety**: Uses RWMutex for concurrent access protection
- **Configurable**: Rate limits can be configured via environment variables

## Configuration

Rate limiting is configured through environment variables:

```env
# Allow 100 requests per hour per IP address
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1h
```

### Configuration Options

- `RATE_LIMIT_REQUESTS`: Maximum number of requests allowed in the time window
- `RATE_LIMIT_WINDOW`: Time window duration (supports Go duration format: 1h, 30m, 60s, etc.)

### Examples

```env
# Strict: 10 requests per minute
RATE_LIMIT_REQUESTS=10
RATE_LIMIT_WINDOW=1m

# Moderate: 1000 requests per hour
RATE_LIMIT_REQUESTS=1000
RATE_LIMIT_WINDOW=1h

# Lenient: 10000 requests per day
RATE_LIMIT_REQUESTS=10000
RATE_LIMIT_WINDOW=24h
```

## Response Format

When rate limit is exceeded, the API returns:

```json
{
  "error": "rate_limit_exceeded",
  "message": "Too many requests. Please try again later."
}
```

HTTP Status Code: `429 Too Many Requests`

## Implementation Details

### Memory Management

The rate limiter includes automatic cleanup to prevent memory leaks:

- Clients not seen for 3 minutes are automatically removed
- Cleanup runs every minute in a background goroutine
- Thread-safe cleanup using mutex locks

### IP Address Detection

The middleware uses Gin's `c.ClientIP()` method which:

- Checks `X-Forwarded-For` header first
- Falls back to `X-Real-IP` header
- Finally uses the direct connection IP

### Thread Safety

All operations are protected by RWMutex:

- Read operations (checking existing clients) use RLock
- Write operations (adding new clients, cleanup) use Lock

## Usage

The rate limiter is automatically applied to all routes through the router setup:

```go
// In router.go
engine.Use(r.rateLimiter.RateLimitMiddleware())
```

## Testing Rate Limits

To test the rate limiting functionality:

1. Start the server
2. Make multiple rapid requests to any endpoint
3. After exceeding the limit, you should receive 429 responses

Example using curl:

```bash
# Make rapid requests to test rate limiting
for i in {1..110}; do
  curl -w "%{http_code}\n" -o /dev/null -s http://localhost:8000/health
done
```

## Monitoring

The rate limiter provides several implicit monitoring capabilities:

- HTTP 429 responses indicate rate limit violations
- Access logs show which IPs are being rate limited
- Memory usage can be monitored through the client map size

## Performance Considerations

- **Memory Usage**: Each unique IP address creates a new client entry
- **CPU Usage**: Token bucket calculations are lightweight
- **Cleanup Overhead**: Background cleanup runs every minute
- **Lock Contention**: RWMutex minimizes contention for read operations

## Customization

To customize the rate limiting behavior:

1. **Change cleanup interval**: Modify the sleep duration in `cleanupOldClients()`
2. **Change timeout**: Modify the 3-minute timeout for client cleanup
3. **Add different limits per endpoint**: Create multiple rate limiter instances
4. **Add user-based limiting**: Extend to track by user ID instead of IP

## Security Benefits

- **DDoS Protection**: Limits the impact of distributed denial of service attacks
- **Brute Force Prevention**: Slows down password brute force attempts
- **Resource Protection**: Prevents API abuse and resource exhaustion
- **Fair Usage**: Ensures all users get fair access to the API

## Limitations

- **IP-based only**: Does not distinguish between different users behind the same NAT
- **Memory-based**: Rate limit state is lost on server restart
- **Single instance**: Does not share state across multiple server instances

For production deployments with multiple instances, consider using Redis-based rate limiting for shared state.