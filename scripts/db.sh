#!/usr/bin/env bash
# Gerencia os bancos. Uso: ./scripts/db.sh [up|down|status]
set -euo pipefail # para no primeiro erro

# Vai para a raiz do projeto, de onde quer que o script seja chamado.
cd "$(dirname "$0")/.."

# Atalho para não repetir o comando do Compose.
compose() {
  docker compose --env-file .env -f deployments/docker-compose.yml "$@"
}

# Executa o psql dentro do banco informado.
run_sql() {
  local service="$1"
  shift
  compose exec -T "$service" sh -c \
    'psql -q -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"' sh "$@"
}

# Aplica as migrações pendentes em um banco.
migrate() {
  local service="$1" file module version applied

  # Tabela que anota o que já foi aplicado.
  run_sql "$service" -c "SET client_min_messages = warning;
    CREATE TABLE IF NOT EXISTS schema_migrations (
      module TEXT, version TEXT, applied_at TIMESTAMPTZ DEFAULT now(),
      PRIMARY KEY (module, version));" </dev/null

    # sort -V ordena pelo número: V1, V2, ..., V10.
    for file in $(printf '%s\n' migrations/*/*.up.sql | sort -V); do
    [ -e "$file" ] || continue
    module=$(basename "$(dirname "$file")")
    version=$(basename "$file" .up.sql)

    applied=$(run_sql "$service" -tAc "SELECT 1 FROM schema_migrations
      WHERE module = '$module' AND version = '$version'" </dev/null)
    [ "$applied" = "1" ] && continue

    echo "[$service] aplicando $module/$version"
    # Migração e anotação na mesma transação: ou as duas, ou nenhuma.
    {
      cat "$file"
      echo
      echo "INSERT INTO schema_migrations (module, version) VALUES ('$module', '$version');"
    } | run_sql "$service" --single-transaction -f -
  done
}

case "${1:-up}" in
  up)
    compose up -d --wait
    migrate postgres
    migrate postgres_test
    echo "Bancos prontos."
    ;;
  down) compose down ;; # o volume do banco de desenvolvimento é mantido
  status) compose ps ;;
  *) echo "Uso: $0 [up|down|status]"; exit 1 ;;
esac