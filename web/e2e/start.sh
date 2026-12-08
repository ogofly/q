#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
npm --prefix web run build >/dev/null
rm -rf .e2e-data
go run . seed-demo --data .e2e-data >/dev/null
exec go run . serve -addr 127.0.0.1:8099 -data .e2e-data
