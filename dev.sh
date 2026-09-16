#!/usr/bin/env bash
set -e
cd "$(dirname "$0")"

docker compose up -d postgres nats anvil contract-deployer
until [ "$(docker inspect --format='{{.State.Health.Status}}' handover-postgres-1 2>/dev/null)" = "healthy" ]; do
  sleep 1
done

PORT=8081 go -C services/registry run . &
PORT=8082 go -C services/oms run . &
PORT=8083 go -C services/audit-chain-writer run . &

npm --prefix frontend run dev
