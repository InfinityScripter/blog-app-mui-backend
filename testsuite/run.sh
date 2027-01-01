#!/bin/bash
# run.sh [pytest arguments] : contract tests against bin/app.
# POSTGRES_URL is a server where the tests may create databases (default: `make db-up`).
# BACKEND=node NODE_BACKEND_DIR=path runs them against the previous backend.
set -euo pipefail
cd "$(dirname "$0")"
python=${PYTHON:-../.venv/bin/python}
if [ ! -x "$python" ]; then
  python3 -m venv ../.venv && ../.venv/bin/pip install -q -r requirements.txt
fi
exec "$python" -m pytest --backend="${BACKEND:-go}" \
  --postgresql="${POSTGRES_URL:-postgresql://postgres:postgres@127.0.0.1:5432/postgres}" "$@"
