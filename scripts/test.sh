#!/usr/bin/env bash
# Sobe os bancos e roda todos os testes, incluindo os de integração.
set -euo pipefail
cd "$(dirname "$0")/.."

./scripts/db.sh

# Carrega o .env e aponta para o banco de TESTE.
set -a
. ./.env
set +a
export RUN_INTEGRATION=1 DB_HOST=localhost DB_PORT=5433 DB_NAME=ordering_test

# -count=1 evita reaproveitar resultados antigos.
go test -count=1 ./...