# Rate Limit Test Script (PowerShell)
# This script tests the rate limiting functionality of the auth-go service

Write-Host "🧪 Testing Rate Limiting Functionality" -ForegroundColor Cyan
Write-Host "=======================================" -ForegroundColor Cyan

# Configuration
$BaseUrl = "http://localhost:8000"
$Endpoint = "/health"
$TestRequests = 15  # More than the default limit to trigger rate limiting

Write-Host "📋 Test Configuration:" -ForegroundColor Yellow
Write-Host "  - Base URL: $BaseUrl" -ForegroundColor White
Write-Host "  - Endpoint: $Endpoint" -ForegroundColor White
Write-Host "  - Test Requests: $TestRequests" -ForegroundColor White
Write-Host ""

Write-Host "🚀 Making $TestRequests requests to test rate limiting..." -ForegroundColor Green
Write-Host ""

# Counters for successful and rate-limited requests
$SuccessCount = 0
$RateLimitedCount = 0

for ($i = 1; $i -le $TestRequests; $i++) {
    try {
        # Make request and capture response
        $Response = Invoke-WebRequest -Uri "$BaseUrl$Endpoint" -Method GET -ErrorAction SilentlyContinue
        $HttpCode = $Response.StatusCode
        
        if ($HttpCode -eq 200) {
            Write-Host "✅ Request $i`: Success (HTTP $HttpCode)" -ForegroundColor Green
            $SuccessCount++
        }
    }
    catch {
        $HttpCode = $_.Exception.Response.StatusCode.Value__
        
        if ($HttpCode -eq 429) {
            Write-Host "🚫 Request $i`: Rate Limited (HTTP $HttpCode)" -ForegroundColor Red
            $RateLimitedCount++
        }
        else {
            Write-Host "❌ Request $i`: Unexpected response (HTTP $HttpCode)" -ForegroundColor Yellow
        }
    }
    
    # Small delay between requests
    Start-Sleep -Milliseconds 100
}

Write-Host ""
Write-Host "📊 Test Results:" -ForegroundColor Cyan
Write-Host "  - Successful requests: $SuccessCount" -ForegroundColor Green
Write-Host "  - Rate limited requests: $RateLimitedCount" -ForegroundColor Red
Write-Host "  - Total requests: $TestRequests" -ForegroundColor White

if ($RateLimitedCount -gt 0) {
    Write-Host ""
    Write-Host "✅ Rate limiting is working correctly!" -ForegroundColor Green
    Write-Host "   Some requests were properly rejected with HTTP 429." -ForegroundColor White
}
else {
    Write-Host ""
    Write-Host "⚠️  Rate limiting may not be working as expected." -ForegroundColor Yellow
    Write-Host "   All requests succeeded. Check your configuration." -ForegroundColor White
}

Write-Host ""
Write-Host "💡 To test more thoroughly:" -ForegroundColor Cyan
Write-Host "   - Adjust RATE_LIMIT_REQUESTS and RATE_LIMIT_WINDOW in .env" -ForegroundColor White
Write-Host "   - Restart the server and run this script again" -ForegroundColor White
Write-Host "   - Try with different endpoints: /api/v1/auth/signup, etc." -ForegroundColor White