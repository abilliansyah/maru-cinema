# API Testing Script for Windows PowerShell
# Tests all backend endpoints

$BaseUrl = "http://localhost:8080"
$Token = ""

Write-Host "Film Streaming API Testing" -ForegroundColor Cyan
Write-Host "================================" -ForegroundColor Cyan
Write-Host ""

function Pass($msg) {
    Write-Host "[PASS] $msg" -ForegroundColor Green
}

function Fail($msg) {
    Write-Host "[FAIL] $msg" -ForegroundColor Red
    exit 1
}

function Info($msg) {
    Write-Host "[INFO] $msg" -ForegroundColor Yellow
}

# Check if server is running
Info "Checking if server is running..."
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/healthz" -Method Get -UseBasicParsing -ErrorAction Stop
    Pass "Server is running (HTTP $($response.StatusCode))"
} catch {
    Fail "Server is not running on $BaseUrl"
}
Write-Host ""

# Test 1: Get Films
Info "Test 1: GET /films"
try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/films" -Method Get
    if ($response.Count -gt 0) {
        $count = $response.Count
        Pass "Films retrieved successfully ($count films)"
    } else {
        Fail "Failed to get films: empty list"
    }
} catch {
    Fail "Failed to get films: $_"
}
Write-Host ""

# Test 2: Get Film by Slug
Info "Test 2: GET /films/inception"
try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/films/inception" -Method Get
    if ($response.title -eq "Inception") {
        Pass "Film detail retrieved successfully: $($response.title) ($($response.release_year))"
    } else {
        Fail "Failed to get film detail"
    }
} catch {
    Fail "Failed to get film detail: $_"
}
Write-Host ""

# Test 3: Search Films
Info "Test 3: GET /search?q=dark"
try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/search?q=dark" -Method Get
    if ($response.Count -gt 0) {
        Pass "Search executed successfully ($($response.Count) match found)"
    } else {
        Fail "Failed to search films: no match"
    }
} catch {
    Fail "Failed to search films: $_"
}
Write-Host ""

# Test 4: Register User
Info "Test 4: POST /auth/register"
$timestamp = [int][double]::Parse((Get-Date -UFormat %s))
$testEmail = "test$timestamp@example.com"
$registerBody = @{
    email = $testEmail
    password = "password123"
    display_name = "Test User"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/auth/register" -Method Post `
        -ContentType "application/json" `
        -Body $registerBody
    
    if ($response.token) {
        $Token = $response.token
        Pass "User registered successfully"
        Info "Token: $($Token.Substring(0, [Math]::Min(25, $Token.Length)))..."
    } else {
        Fail "Failed to register user"
    }
} catch {
    Fail "Failed to register user: $_"
}
Write-Host ""

# Test 5: Login
Info "Test 5: POST /auth/login"
$loginBody = @{
    email = $testEmail
    password = "password123"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/auth/login" -Method Post `
        -ContentType "application/json" `
        -Body $loginBody
    
    if ($response.token) {
        Pass "User logged in successfully"
    } else {
        Fail "Failed to login"
    }
} catch {
    Fail "Failed to login: $_"
}
Write-Host ""

# Test 6: Add to Watchlist (Authenticated)
Info "Test 6: POST /watchlist/inception (authenticated)"
try {
    $headers = @{
        "Authorization" = "Bearer $Token"
    }
    $response = Invoke-WebRequest -Uri "$BaseUrl/watchlist/inception" -Method Post `
        -Headers $headers -UseBasicParsing
    
    Pass "Film added to watchlist (HTTP $($response.StatusCode))"
} catch {
    Fail "Failed to add to watchlist: $_"
}
Write-Host ""

# Test 7: Get Watchlist (Authenticated)
Info "Test 7: GET /watchlist (authenticated)"
try {
    $headers = @{
        "Authorization" = "Bearer $Token"
    }
    $response = Invoke-RestMethod -Uri "$BaseUrl/watchlist" -Method Get -Headers $headers
    
    if ($response.Count -gt 0) {
        Pass "Watchlist retrieved successfully ($($response.Count) item)"
    } else {
        Fail "Failed to get watchlist"
    }
} catch {
    Fail "Failed to get watchlist: $_"
}
Write-Host ""

# Test 8: Get Playback Stream URL
Info "Test 8: GET /films/inception/playback"
try {
    $response = Invoke-RestMethod -Uri "$BaseUrl/films/inception/playback" -Method Get
    
    if ($response.url) {
        Pass "Stream URL retrieved successfully: $($response.url)"
    } else {
        Fail "Failed to get stream URL"
    }
} catch {
    Fail "Failed to get stream URL: $_"
}
Write-Host ""

# Test 9: Remove from Watchlist (Authenticated)
Info "Test 9: DELETE /watchlist/inception (authenticated)"
try {
    $headers = @{
        "Authorization" = "Bearer $Token"
    }
    $response = Invoke-WebRequest -Uri "$BaseUrl/watchlist/inception" -Method Delete -Headers $headers -UseBasicParsing
    Pass "Film removed from watchlist (HTTP $($response.StatusCode))"
} catch {
    Fail "Failed to remove from watchlist: $_"
}
Write-Host ""

# Test 10: Unauthorized Access
Info "Test 10: GET /watchlist (without token)"
try {
    $response = Invoke-WebRequest -Uri "$BaseUrl/watchlist" -Method Get -UseBasicParsing -ErrorAction Stop
    Fail "Should return 401 for unauthorized access, got: $($response.StatusCode)"
} catch {
    if ($_.Exception.Response.StatusCode.value__ -eq 401 -or $_.Exception.Response.StatusCode -eq 401) {
        Pass "Unauthorized access properly rejected with 401"
    } else {
        Fail "Expected 401, got: $($_.Exception.Response.StatusCode)"
    }
}
Write-Host ""

# Summary
Write-Host "================================" -ForegroundColor Cyan
Write-Host "All tests passed successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Test Summary:"
Write-Host "  - Health Check: [OK]"
Write-Host "  - Films List: [OK]"
Write-Host "  - Film Detail: [OK]"
Write-Host "  - Search: [OK]"
Write-Host "  - Register: [OK]"
Write-Host "  - Login: [OK]"
Write-Host "  - Add to Watchlist: [OK]"
Write-Host "  - Get Watchlist: [OK]"
Write-Host "  - Get Stream URL: [OK]"
Write-Host "  - Remove from Watchlist: [OK]"
Write-Host "  - Unauthorized Access: [OK]"
Write-Host ""
Write-Host "Test User: $testEmail"
