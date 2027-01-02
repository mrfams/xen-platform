#!/usr/bin/env bash
# Smoke test for the new HR read routes. Prints status and a short body.
set -u
API=http://localhost:8080
LOGIN=$(curl -s -X POST "$API/v1/auth/login" -H 'content-type: application/json' \
  -d '{"email":"owner@xeem.test","password":"XeemDemo!2026"}')
TOKEN=$(printf '%s' "$LOGIN" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
if [ -z "$TOKEN" ]; then
  echo "login failed: $LOGIN"
  exit 1
fi
echo "login ok"

get() {
  local path="$1"
  local body code
  body=$(curl -s -w '\n%{http_code}' -H "authorization: Bearer $TOKEN" "$API$path")
  code=$(printf '%s' "$body" | tail -1)
  body=$(printf '%s' "$body" | sed '$d')
  printf '%-46s %s  %s\n' "$path" "$code" "$(printf '%s' "$body" | cut -c1-110)"
}

EMP=$(curl -s -H "authorization: Bearer $TOKEN" "$API/v1/employees" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
echo "employee: $EMP"

get /v1/employees
get "/v1/employees/$EMP/profile"
get /v1/employments
get /v1/jobs
get /v1/candidates
get /v1/interviews
get /v1/performance-cycles
get /v1/performance-reviews
get /v1/goals
get /v1/salary-bands
get /v1/raise-proposals
get /v1/policies
get /v1/courses
get /v1/course-enrolments
get /v1/surveys
get /v1/workflows
get /v1/headcount-plans
get /v1/org/assignments
get /v1/permits
get /v1/contracts
get /v1/contract-types
get /v1/arrangements
get /v1/classifications
get /v1/changes
get /v1/time-rules
get /v1/timesheets
get /v1/offboarding
get /v1/permits
