#!/bin/bash
set -e

# Kill any existing server
killall shop-cart || true

echo "Starting Server..."
./shop-cart &
PID=$!
sleep 2

echo "Registering..."
REG_RES=$(curl -s -X POST http://localhost:8080/register -H "Content-Type: application/json" -d '{"username": "testuser", "password": "password123", "email": "test@example.com", "full_name": "Test User"}')
echo "Register Response: $REG_RES"
# Check if conflict (already exists from previous run)
if [[ $REG_RES == *"already taken"* ]]; then
    echo "User already exists, proceeding to login..."
fi

echo "Logging in..."
LOGIN_RES=$(curl -s -X POST http://localhost:8080/login -H "Content-Type: application/json" -d '{"username": "testuser", "password": "password123"}')
echo "Login Response: $LOGIN_RES"
TOKEN=$(echo $LOGIN_RES | grep -o '"token":"[^"]*"' | cut -d":" -f2 | tr -d '"')

if [[ -z "$TOKEN" ]]; then
    echo "Failed to get token"
    kill $PID
    exit 1
fi
echo "Token: $TOKEN"

echo "Getting Profile (Protected)..."
PROFILE_RES=$(curl -s -X GET http://localhost:8080/profile -H "Authorization: Bearer $TOKEN")
echo "Profile: $PROFILE_RES"

echo "Updating Profile..."
UPDATE_RES=$(curl -s -X PUT http://localhost:8080/profile -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"full_name": "Updated Name", "email": "updated@example.com"}')
echo "Updated Profile: $UPDATE_RES"

echo "Changing Password..."
PASS_RES=$(curl -s -X POST http://localhost:8080/change-password -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d '{"old_password": "password123", "new_password": "newpassword456"}')
echo "Change Password Response: $PASS_RES"

# Verify new password by logging in again
echo "Logging in with new password..."
LOGIN_NEW_RES=$(curl -s -X POST http://localhost:8080/login -H "Content-Type: application/json" -d '{"username": "testuser", "password": "newpassword456"}')
echo "Login Res (New Pass): $LOGIN_NEW_RES"
TOKEN_NEW=$(echo $LOGIN_NEW_RES | grep -o '"token":"[^"]*"' | cut -d":" -f2 | tr -d '"')

if [[ -n "$TOKEN_NEW" ]]; then
    echo "SUCCESS: Logged in with new password."
else
    echo "FAILURE: Could not login with new password."
fi

kill $PID
