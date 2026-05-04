#!/bin/bash
set -e

BASE_URL="http://localhost:8081/api/orders"
USER_ID="6ba7b810-9dad-11d1-80b4-00c04fd43001"
PRODUCT_ID="550e8400-e29b-41d4-a716-446655440001"

echo "Generating transactions..."

for i in $(seq 1 10); do
  curl -s -X POST "$BASE_URL" \
    -H "Content-Type: application/json" \
    -d "{\"user_id\": \"$USER_ID\", \"product_id\": \"$PRODUCT_ID\", \"quantity\": 1, \"amount\": 1}" &
done

wait
echo "Done generating transactions."
