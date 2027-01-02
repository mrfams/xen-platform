#!/usr/bin/env bash
# Second person: approve and post the run, build the pay file, then the
# owner approves that file. This shows the maker-checker control for real.
set -u
API=http://127.0.0.1:8080
jget() { sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p" <<< "$1"; }

OWNER=$(curl -s -X POST "$API/v1/auth/login" -H 'Content-Type: application/json' -d '{"email":"owner@xeem.test","password":"XeemDemo!2026"}')
OT=$(jget "$OWNER" token)
OA="Authorization: Bearer $OT"

echo "[seed2] add a manager"
curl -s -X POST "$API/v1/members" -H "$OA" -H 'Content-Type: application/json' \
  -d '{"email":"approver@xeem.test","name":"Mariama Sanyang","password":"XeemDemo!2026","role":"manager"}' | head -c 120; echo

APP=$(curl -s -X POST "$API/v1/auth/login" -H 'Content-Type: application/json' -d '{"email":"approver@xeem.test","password":"XeemDemo!2026"}')
AT=$(jget "$APP" token)
if [ -z "$AT" ]; then echo "[seed2] manager login failed: $APP"; exit 1; fi
AA="Authorization: Bearer $AT"

RID=$(curl -s "$API/v1/pay-runs" -H "$OA" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -1)
echo "[seed2] run $RID"

echo "[seed2] manager approves"
curl -s -X POST "$API/v1/pay-runs/$RID/approve" -H "$AA" -H 'Content-Type: application/json' -d '{}' | head -c 160; echo
echo "[seed2] manager posts"
curl -s -X POST "$API/v1/pay-runs/$RID/post" -H "$AA" -H 'Content-Type: application/json' -d '{}' | head -c 200; echo

echo "[seed2] manager builds the pay file"
FILE=$(curl -s "$API/v1/pay-runs/$RID/bank-file" -H "$AA")
BID=$(jget "$FILE" batch_id)
echo "[seed2] batch $BID"

if [ -n "$BID" ]; then
  echo "[seed2] owner approves the pay file"
  curl -s -X POST "$API/v1/pay-runs/$RID/payment-batch/approve" -H "$OA" -H 'Content-Type: application/json' \
    -d "{\"batch_id\":\"$BID\"}" | head -c 300; echo
fi

echo "[seed2] log in: owner@xeem.test or approver@xeem.test / XeemDemo!2026"
