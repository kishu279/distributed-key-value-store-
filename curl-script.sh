#!/bin/bash

BASE_URL="http://localhost:3000"

EMAIL="souravpoddar6677@gmail.com"

# Multiple KV IDs to test consistent hashing
KV_IDS=(
    "user-001" "user-002" "user-003" "user-004" "user-005"
    "user-006" "user-007" "user-008" "user-009" "user-010"
    "user-011" "user-012" "user-013" "user-014" "user-015"
    "user-016" "user-017" "user-018" "user-019" "user-020"
    "user-021" "user-022" "user-023" "user-024" "user-025"
    "user-026" "user-027" "user-028" "user-029" "user-030"
)

# Passwords will rotate across requests
PASSWORDS=(
    93042
    123456
    456789
    789012
    654321
)

UPDATED_PASSWORDS=(
    111111
    222222
    333333
    444444
    555555
)

for i in "${!KV_IDS[@]}"; do

    KVID="${KV_IDS[$i]}"

    # Rotate password values
    INDEX=$((i % ${#PASSWORDS[@]}))

    PASSWORD="${PASSWORDS[$INDEX]}"
    UPDATED_PASSWORD="${UPDATED_PASSWORDS[$INDEX]}"

    echo ""
    echo "=========================================="
    echo "KV ID: $KVID"
    echo "EMAIL: $EMAIL"
    echo "=========================================="

    # POST: Create
    echo ""
    echo "========== CREATE =========="

    curl -i -L \
        -X POST "$BASE_URL/v1/kv/createUserKey/$KVID" \
        -H "Content-Type: application/json" \
        -d "{\"Email\":\"$EMAIL\",\"password\":$PASSWORD}"

    # GET: Read
    echo ""
    echo "========== READ =========="

    curl -i -L -G \
        "$BASE_URL/v1/kv/getUserKey/$KVID" \
        --data-urlencode "EMAIL=$EMAIL"

    # PUT: Update
    echo ""
    echo "========== UPDATE =========="

    curl -i -L \
        -X PUT "$BASE_URL/v1/kv/updateUserKey/$KVID" \
        -H "Content-Type: application/json" \
        -d "{\"Email\":\"$EMAIL\",\"password\":$UPDATED_PASSWORD}"

    # GET: Verify
    echo ""
    echo "========== VERIFY =========="

    curl -i -L -G \
        "$BASE_URL/v1/kv/getUserKey/$KVID" \
        --data-urlencode "EMAIL=$EMAIL"

    echo ""
    echo "Completed: $KVID"
    echo "------------------------------------------"

done

echo ""
echo "All KV tests completed!"
