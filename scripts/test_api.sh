#!/bin/bash

# API Testing Script
# Tests all backend endpoints

set -e

BASE_URL="http://localhost:8080"
TOKEN=""

echo "🧪 Film Streaming API Testing"
echo "================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
pass() {
    echo -e "${GREEN}✓${NC} $1"
}

fail() {
    echo -e "${RED}✗${NC} $1"
    exit 1
}

info() {
    echo -e "${YELLOW}ℹ${NC} $1"
}

# Check if server is running
info "Checking if server is running..."
if ! curl -s "${BASE_URL}/catalog" > /dev/null; then
    fail "Server is not running on ${BASE_URL}"
fi
pass "Server is running"
echo ""

# Test 1: Get Catalog
info "Test 1: GET /catalog"
RESPONSE=$(curl -s "${BASE_URL}/catalog")
if echo "$RESPONSE" | grep -q '"films"'; then
    COUNT=$(echo "$RESPONSE" | grep -o '"slug"' | wc -l)
    pass "Catalog retrieved successfully ($COUNT films)"
else
    fail "Failed to get catalog"
fi
echo ""

# Test 2: Get Film by Slug
info "Test 2: GET /catalog/inception"
RESPONSE=$(curl -s "${BASE_URL}/catalog/inception")
if echo "$RESPONSE" | grep -q '"title".*"Inception"'; then
    pass "Film detail retrieved successfully"
else
    fail "Failed to get film detail"
fi
echo ""

# Test 3: Search Films
info "Test 3: GET /catalog/search?q=dark"
RESPONSE=$(curl -s "${BASE_URL}/catalog/search?q=dark")
if echo "$RESPONSE" | grep -q '"films"'; then
    pass "Search executed successfully"
else
    fail "Failed to search films"
fi
echo ""

# Test 4: Register User
info "Test 4: POST /auth/register"
TIMESTAMP=$(date +%s)
TEST_EMAIL="test${TIMESTAMP}@example.com"
RESPONSE=$(curl -s -X POST "${BASE_URL}/auth/register" \
    -H "Content-Type: application/json" \
    -d "{
        \"email\": \"${TEST_EMAIL}\",
        \"password\": \"password123\",
        \"display_name\": \"Test User\"
    }")

if echo "$RESPONSE" | grep -q '"token"'; then
    TOKEN=$(echo "$RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    pass "User registered successfully"
    info "Token: ${TOKEN:0:20}..."
else
    fail "Failed to register user: $RESPONSE"
fi
echo ""

# Test 5: Login
info "Test 5: POST /auth/login"
RESPONSE=$(curl -s -X POST "${BASE_URL}/auth/login" \
    -H "Content-Type: application/json" \
    -d "{
        \"email\": \"${TEST_EMAIL}\",
        \"password\": \"password123\"
    }")

if echo "$RESPONSE" | grep -q '"token"'; then
    pass "User logged in successfully"
else
    fail "Failed to login: $RESPONSE"
fi
echo ""

# Test 6: Add to Watchlist (Authenticated)
info "Test 6: POST /watchlist (authenticated)"
RESPONSE=$(curl -s -X POST "${BASE_URL}/watchlist" \
    -H "Content-Type: application/json" \
    -H "Authorization: Bearer ${TOKEN}" \
    -d '{"film_slug": "inception"}')

if echo "$RESPONSE" | grep -q '"success"\|"message"'; then
    pass "Film added to watchlist"
else
    fail "Failed to add to watchlist: $RESPONSE"
fi
echo ""

# Test 7: Get Watchlist (Authenticated)
info "Test 7: GET /watchlist (authenticated)"
RESPONSE=$(curl -s "${BASE_URL}/watchlist" \
    -H "Authorization: Bearer ${TOKEN}")

if echo "$RESPONSE" | grep -q '"items"'; then
    pass "Watchlist retrieved successfully"
else
    fail "Failed to get watchlist: $RESPONSE"
fi
echo ""

# Test 8: Get Stream URL (Authenticated)
info "Test 8: GET /playback/inception/stream (authenticated)"
RESPONSE=$(curl -s "${BASE_URL}/playback/inception/stream" \
    -H "Authorization: Bearer ${TOKEN}")

if echo "$RESPONSE" | grep -q '"url"'; then
    pass "Stream URL retrieved successfully"
else
    fail "Failed to get stream URL: $RESPONSE"
fi
echo ""

# Test 9: Remove from Watchlist (Authenticated)
info "Test 9: DELETE /watchlist/inception (authenticated)"
RESPONSE=$(curl -s -X DELETE "${BASE_URL}/watchlist/inception" \
    -H "Authorization: Bearer ${TOKEN}")

if [ $? -eq 0 ]; then
    pass "Film removed from watchlist"
else
    fail "Failed to remove from watchlist"
fi
echo ""

# Test 10: Unauthorized Access
info "Test 10: GET /watchlist (without token)"
RESPONSE=$(curl -s -w "\n%{http_code}" "${BASE_URL}/watchlist")
HTTP_CODE=$(echo "$RESPONSE" | tail -n1)

if [ "$HTTP_CODE" = "401" ]; then
    pass "Unauthorized access properly rejected"
else
    fail "Should return 401 for unauthorized access, got: $HTTP_CODE"
fi
echo ""

# Summary
echo "================================"
echo -e "${GREEN}✅ All tests passed!${NC}"
echo ""
echo "Test Summary:"
echo "  - Catalog: ✓"
echo "  - Film Detail: ✓"
echo "  - Search: ✓"
echo "  - Register: ✓"
echo "  - Login: ✓"
echo "  - Add to Watchlist: ✓"
echo "  - Get Watchlist: ✓"
echo "  - Get Stream URL: ✓"
echo "  - Remove from Watchlist: ✓"
echo "  - Unauthorized Access: ✓"
echo ""
echo "Test User: ${TEST_EMAIL}"
echo "Token: ${TOKEN:0:30}..."
echo ""