#!/usr/bin/env bash
# Seed a small demo company in the local database so the screens show real rows.
set -u
API=http://127.0.0.1:8080

jget() { sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p" <<< "$1"; }

echo "[seed] sign up"
SIGNUP=$(curl -s -X POST "$API/v1/auth/signup" -H 'Content-Type: application/json' \
  -d '{"company_name":"Kanifing Trading","email":"owner@xeem.test","password":"XeemDemo!2026","name":"Demo Owner","country":"GM","currency":"GMD"}')
TOKEN=$(jget "$SIGNUP" token)
if [ -z "$TOKEN" ]; then
  echo "[seed] signup failed: $SIGNUP"
  LOGIN=$(curl -s -X POST "$API/v1/auth/login" -H 'Content-Type: application/json' -d '{"email":"owner@xeem.test","password":"XeemDemo!2026"}')
  TOKEN=$(jget "$LOGIN" token)
  [ -z "$TOKEN" ] && { echo "[seed] login failed: $LOGIN"; exit 1; }
fi
AUTH="Authorization: Bearer $TOKEN"
echo "[seed] signed in"

echo "[seed] install Gambia pack"
curl -s -X POST "$API/v1/packs/gm/install" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | head -c 200; echo

make_emp() {
  local first=$1 last=$2 mail=$3 pay=$4
  local out id
  out=$(curl -s -X POST "$API/v1/employees" -H "$AUTH" -H 'Content-Type: application/json' \
    -d "{\"first_name\":\"$first\",\"last_name\":\"$last\",\"email\":\"$mail\",\"start_date\":\"2023-01-01\",\"custom_fields\":{}}")
  id=$(jget "$out" id)
  if [ -z "$id" ]; then echo "[seed] employee $first failed: $out"; return; fi
  curl -s -X POST "$API/v1/employees/terms" -H "$AUTH" -H 'Content-Type: application/json' \
    -d "{\"employee_id\":\"$id\",\"kind\":\"salary\",\"amount_cents\":$pay,\"pay_frequency\":\"monthly\",\"effective_from\":\"2023-01-01\"}" > /dev/null
  echo "$id"
}

echo "[seed] employees"
E1=$(make_emp Awa Jallow awa@xeem.test 5000000)
E2=$(make_emp Musa Ceesay musa@xeem.test 3500000)
E3=$(make_emp Fatou Bah fatou@xeem.test 2800000)
echo "[seed] made 3 employees: $E1 $E2 $E3"

echo "[seed] pay run"
RUN=$(curl -s -X POST "$API/v1/pay-runs" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"label":"January 2026","period_start":"2026-01-01","period_end":"2026-01-31","pay_date":"2026-01-31"}')
RID=$(jget "$RUN" id)
echo "[seed] run id: $RID"
curl -s -X POST "$API/v1/pay-runs/$RID/calculate" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | head -c 160; echo
curl -s -X POST "$API/v1/pay-runs/$RID/approve" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | head -c 160; echo
curl -s -X POST "$API/v1/pay-runs/$RID/post" -H "$AUTH" -H 'Content-Type: application/json' -d '{}' | head -c 200; echo

echo "[seed] sales and costs"
curl -s -X POST "$API/v1/invoices" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"number":"INV-1001","customer_name":"Banjul Retail Ltd","issue_date":"2026-01-05","due_date":"2026-02-04","send":true,"lines":[{"description":"Stock supply","quantity":"1","unit_cents":1250000,"tax_cents":0}]}' | head -c 160; echo
curl -s -X POST "$API/v1/bills" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"number":"BILL-2001","vendor_name":"Serekunda Wholesale","issue_date":"2026-01-08","due_date":"2026-02-07","lines":[{"description":"Goods","quantity":"1","unit_cents":640000,"tax_cents":0,"account_code":"5030"}]}' | head -c 160; echo
curl -s -X POST "$API/v1/bills" -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"number":"BILL-2002","vendor_name":"Gambia Power","issue_date":"2026-01-10","due_date":"2026-01-31","lines":[{"description":"Electricity","quantity":"1","unit_cents":95500,"tax_cents":0,"account_code":"5030"}]}' | head -c 160; echo

echo "[seed] done. Log in as owner@xeem.test / XeemDemo!2026"
