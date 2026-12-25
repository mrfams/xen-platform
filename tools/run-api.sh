#!/bin/bash
cd "$(dirname "$0")/../apps/api" || exit 1
while IFS='=' read -r k v; do
  [ -z "$k" ] && continue
  case "$k" in \#*) continue;; esac
  v=${v%$'\r'}
  if [ "${v:0:1}" = '"' ] && [ "${v: -1}" = '"' ]; then v=${v:1:-1}; fi
  export "$k=$v"
done < ../../.env
nohup ../../tools/go/bin/go.exe run ./cmd/api > ../../tools/api.log 2>&1 &
echo $! > ../../tools/api.pid
