#!/usr/bin/env bash
# Add bank accounts to the demo staff, then build and approve a pay file.
set -u
API=http://127.0.0.1:8080
jget() { sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p" <<< "$1"; }

OT=$(jget "$(curl -s -X POST "$API/v1/auth/login" -H 'Content-Type: application/json' -d '{"email":"owner@flow.test","password":"FlowDemo!2026"}')" token)
AT=$(jget "$(curl -s -X POST "$API/v1/auth/login" -H 'Content-Type: application/json' -d '{"email":"approver@flow.test","password":"FlowDemo!2026"}')" token)
if [ -z "$OT" ] || [ -z "$AT" ]; then echo "[seed3] login failed"; exit 1; fi
OA="Authorization: Bearer $OT"
AA="Authorization: Bearer $AT"

IDS=$(curl -s "$API/v1/employees" -H "$OA" | grep -o '"id":"[^"]*"' | sed 's/"id":"//;s/"//' | head -3)
i=0
for id in $IDS; do
  i=$((i+1))
  out=$(curl -s -X POST "$API/v1/employees/$id/bank" -H "$OA" -H 'Content-Type: application/json' \
    -d "{\"holder\":\"Demo Staff $i\",\"account_number\":\"00012345678$i\",\"routing_number\":\"021000021\"}")
  echo "[seed3] bank for $id: $(echo "$out" | head -c 120)"
done

RID=$(curl -s "$API/v1/pay-runs" -H "$OA" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p' | head -1)
echo "[seed3] building pay file for run $RID"
FILE=$(curl -s "$API/v1/pay-runs/$RID/bank-file" -H "$AA")
echo "[seed3] file: $(echo "$FILE" | head -c 200)"
BID=$(jget "$FILE" batch_id)
if [ -n "$BID" ]; then
  echo "[seed3] owner approves batch $BID"
  curl -s -X POST "$API/v1/pay-runs/$RID/payment-batch/approve" -H "$OA" -H 'Content-Type: application/json' -d "{\"batch_id\":\"$BID\"}" | head -c 300; echo
else
  echo "[seed3] no batch id returned"
fi
