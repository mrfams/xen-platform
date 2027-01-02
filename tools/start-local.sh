#!/usr/bin/env bash
# Start Xeem on this machine for a look in the browser.
# Local Postgres only. Never uses the cloud database in .env.
set -u
cd "$(dirname "$0")/.."
export PATH="$PWD/tools/pgdl/bin:$PATH"

# A separate, empty cluster for this look, so old test tables cannot clash.
DATA=tools/pgdl/appdata
PORT=5435
DB_URL="postgres://xeem@127.0.0.1:$PORT/postgres?sslmode=disable"

if [ ! -d "$DATA" ]; then
  echo "[xeem] making a fresh database folder"
  initdb.exe -U xeem -A trust -D "$DATA" -E UTF8 > tools/initdb.log 2>&1 || { echo "[xeem] initdb failed, see tools/initdb.log"; exit 1; }
fi

echo "[xeem] starting local Postgres on $PORT"
pg_ctl.exe -D "$DATA" -l tools/pgtest.log -o "-p $PORT -h 127.0.0.1" -w start || echo "[xeem] Postgres already up"

echo "[xeem] building API"
GOMAXPROCS=2 tools/go/bin/go.exe -C apps/api build -p 1 -o "$PWD/tools/xeem-api.exe" ./cmd/api || { echo "[xeem] API build failed"; exit 1; }

DATABASE_URL="$DB_URL" PORT=8080 RUN_MIGRATIONS=true XEEM_FILING_ENABLED=true \
  JWT_SECRET="local-dev-only-secret-not-for-production" APP_URL=http://localhost:3000 \
  tools/xeem-api.exe > tools/api.log 2>&1 &
API_PID=$!
echo "[xeem] API pid $API_PID on 8080"

for i in $(seq 1 40); do
  sleep 1
  if curl -fsS http://127.0.0.1:8080/healthz > /dev/null 2>&1; then echo "[xeem] API healthy"; break; fi
done

echo "[xeem] building agent"
(cd apps/agent && npx tsc -p tsconfig.json) || echo "[xeem] agent build failed"

DATABASE_URL="$DB_URL" AGENT_PORT=8199 XEEM_API_URL=http://127.0.0.1:8080 WEB_ORIGIN=http://localhost:3000 node apps/agent/dist/server.js > tools/agent.log 2>&1 &
echo "[xeem] agent pid $? on 8199"

echo "[xeem] starting web on 3000"
cd apps/web && NEXT_TELEMETRY_DISABLED=1 npx next dev -p 3000 > ../../tools/web.log 2>&1 &
echo "[xeem] web started, logs in tools/web.log"
wait
