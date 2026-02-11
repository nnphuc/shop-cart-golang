#!/bin/bash
set -e

echo "Starting Server..."
./shop-cart &
PID=$!
sleep 2

echo "Creating Shop..."
SHOP_RES=$(curl -s -X POST http://localhost:8080/shops -H "Content-Type: application/json" -d '{"name": "My Shop", "owner_id": "user1"}')
echo "Shop: $SHOP_RES"
SHOP_ID=$(echo $SHOP_RES | grep -o '"id":"[^"]*"' | cut -d":" -f2 | tr -d '"')

echo "Creating Item..."
ITEM_RES=$(curl -s -X POST http://localhost:8080/items -H "Content-Type: application/json" -d "{\"name\": \"Laptop\", \"description\": \"Gaming Laptop\", \"price\": 1000, \"shop_id\": \"$SHOP_ID\", \"stock\": 10}")
echo "Item: $ITEM_RES"
ITEM_ID=$(echo $ITEM_RES | grep -o '"id":"[^"]*"' | cut -d":" -f2 | tr -d '"')

echo "Creating Cart..."
CART_RES=$(curl -s -X POST http://localhost:8080/carts)
echo "Cart: $CART_RES"
CART_ID=$(echo $CART_RES | grep -o '"id":"[^"]*"' | cut -d":" -f2 | tr -d '"')

echo "Adding Item to Cart..."
curl -s -X POST http://localhost:8080/carts/$CART_ID/items -H "Content-Type: application/json" -d "{\"id\": \"$ITEM_ID\", \"quantity\": 1}"
echo ""

echo "Creating Offer..."
curl -s -X POST http://localhost:8080/offers -H "Content-Type: application/json" -d '{"code": "SAVE10", "discount_amount": 10, "is_percentage": true, "valid_to": "2030-01-01T00:00:00Z"}'
echo ""

echo "Checking Out..."
ORDER_RES=$(curl -s -X POST http://localhost:8080/checkout -H "Content-Type: application/json" -d "{\"cart_id\": \"$CART_ID\", \"user_id\": \"user1\", \"offer_code\": \"SAVE10\", \"payment_method\": \"credit_card\"}")
echo "Order: $ORDER_RES"

kill $PID
