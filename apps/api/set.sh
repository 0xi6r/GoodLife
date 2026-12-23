#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

# Load KEY=VALUE pairs from an env file without executing it.
# Variables already set in the environment are not overridden, which matches
# how the API itself reads .env. Supports comments, blank lines, an optional
# "export " prefix, and single or double quoted values.
load_env_file() {
  local file="$1" line key value
  [[ -f "$file" ]] || return 0
  while IFS= read -r line || [[ -n "$line" ]]; do
    line="${line%$'\r'}"
    line="${line#"${line%%[![:space:]]*}"}"
    [[ -z "$line" || "$line" == \#* ]] && continue
    line="${line#export }"
    [[ "$line" == *=* ]] || continue
    key="${line%%=*}"
    key="${key%"${key##*[![:space:]]}"}"
    [[ "$key" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || continue
    value="${line#*=}"
    value="${value#"${value%%[![:space:]]*}"}"
    if [[ "$value" =~ ^\'(.*)\'[[:space:]]*(#.*)?$ ]]; then
      value="${BASH_REMATCH[1]}"
    elif [[ "$value" =~ ^\"(.*)\"[[:space:]]*(#.*)?$ ]]; then
      value="${BASH_REMATCH[1]}"
    else
      value="${value%%[[:space:]]#*}"
      value="${value%"${value##*[![:space:]]}"}"
    fi
    if [[ -z "${!key+x}" ]]; then
      export "$key=$value"
    fi
  done < "$file"
}

# Defaults to apps/api/.env next to this script. Override with ENV_FILE=/path/to/file.
load_env_file "${ENV_FILE:-$SCRIPT_DIR/.env}"

RESET_DATABASE_URL="${BOOTSTRAP_DATABASE_URL:-${DATABASE_URL:-}}"
APP_DATABASE_URL="${APP_DATABASE_URL:-${DATABASE_URL:-$RESET_DATABASE_URL}}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@example.test}"
ADMIN_NAME="${ADMIN_NAME:-GoodLife Demo Administrator}"
USING_DEMO_PASSWORD=false
if [[ -z "${ADMIN_PASSWORD:-}" ]]; then
  ADMIN_PASSWORD='GoodLifeDemo123!'
  USING_DEMO_PASSWORD=true
fi
export ADMIN_PASSWORD
BRANCH_CODE="${BRANCH_CODE:-DEMO}"
BRANCH_NAME="${BRANCH_NAME:-GoodLife Demo Facility}"
BRANCH_TIMEZONE="${BRANCH_TIMEZONE:-UTC}"

if [[ -z "$RESET_DATABASE_URL" ]]; then
  echo "Set BOOTSTRAP_DATABASE_URL to a PostgreSQL database-owner connection (or DATABASE_URL if it uses that role), in the environment or in .env." >&2
  exit 1
fi

if ! command -v psql >/dev/null 2>&1; then
  echo "psql is required. Install the PostgreSQL client tools first." >&2
  exit 1
fi

echo "This will DELETE every user-created schema and all data in the target database:"
psql "$RESET_DATABASE_URL" -X -tA -v ON_ERROR_STOP=1 -c 'SELECT current_database()'
echo "The demo administrator will be $ADMIN_EMAIL at facility $BRANCH_CODE."

APP_DATABASE_ROLE="${APP_DB_ROLE:-$(psql "$APP_DATABASE_URL" -X -tA -v ON_ERROR_STOP=1 -c 'SELECT current_user')}"

psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 <<'SQL'
DO $reset$
DECLARE
  schema_name text;
BEGIN
  FOR schema_name IN
    SELECT nspname
    FROM pg_namespace
    WHERE nspname <> 'information_schema'
      AND nspname !~ '^pg_'
  LOOP
    EXECUTE format('DROP SCHEMA %I CASCADE', schema_name);
  END LOOP;
END
$reset$;

CREATE SCHEMA public;
GRANT ALL ON SCHEMA public TO CURRENT_USER;
GRANT USAGE ON SCHEMA public TO PUBLIC;
SQL

psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 -f "$SCRIPT_DIR/migrations/0001_init.up.sql"
psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 -f "$SCRIPT_DIR/migrations/0002_user_profile_photos.up.sql"
psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 -f "$SCRIPT_DIR/migrations/0003_medicine_catalog_restock.up.sql"
psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 -f "$SCRIPT_DIR/migrations/0004_staff_messaging.up.sql"
psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 -f "$SCRIPT_DIR/migrations/0005_patient_account_details.up.sql"

psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 -v app_db_role="$APP_DATABASE_ROLE" <<'SQL'
SELECT format('GRANT USAGE ON SCHEMA %I TO %I', schema_name, :'app_db_role')
FROM unnest(ARRAY['auth', 'admin', 'ehr', 'appointments', 'vitals', 'medications', 'lab', 'insurance', 'notifications', 'audit', 'platform', 'messaging']) AS schemas(schema_name)
\gexec

SELECT format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA %I TO %I', schema_name, :'app_db_role')
FROM unnest(ARRAY['auth', 'admin', 'ehr', 'appointments', 'vitals', 'medications', 'lab', 'insurance', 'notifications', 'audit', 'platform', 'messaging']) AS schemas(schema_name)
\gexec

SELECT format('GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA %I TO %I', schema_name, :'app_db_role')
FROM unnest(ARRAY['auth', 'admin', 'ehr', 'appointments', 'vitals', 'medications', 'lab', 'insurance', 'notifications', 'audit', 'platform', 'messaging']) AS schemas(schema_name)
\gexec

SELECT format('ALTER DEFAULT PRIVILEGES IN SCHEMA %I GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO %I', schema_name, :'app_db_role')
FROM unnest(ARRAY['auth', 'admin', 'ehr', 'appointments', 'vitals', 'medications', 'lab', 'insurance', 'notifications', 'audit', 'platform', 'messaging']) AS schemas(schema_name)
\gexec
SQL

psql "$RESET_DATABASE_URL" -X -v ON_ERROR_STOP=1 \
  -v admin_email="$ADMIN_EMAIL" \
  -v admin_name="$ADMIN_NAME" \
  -v branch_code="$BRANCH_CODE" \
  -v branch_name="$BRANCH_NAME" \
  -v branch_timezone="$BRANCH_TIMEZONE" <<'SQL'
\getenv admin_password ADMIN_PASSWORD
WITH branch AS (
  INSERT INTO admin.branches (id, code, name, timezone)
  VALUES (gen_random_uuid(), :'branch_code', :'branch_name', :'branch_timezone')
  RETURNING id
), admin_user AS (
  INSERT INTO auth.users (id, email, password_hash, role, full_name, status)
  VALUES (
    gen_random_uuid(),
    :'admin_email',
    crypt(:'admin_password', gen_salt('bf', 12)),
    'admin',
    :'admin_name',
    'active'
  )
  RETURNING id
)
INSERT INTO auth.user_branches (user_id, branch_id)
SELECT admin_user.id, branch.id
FROM admin_user CROSS JOIN branch;
\unset admin_password
SQL

echo
echo "Fresh GoodLife database setup is complete."
echo "Admin email: $ADMIN_EMAIL"
if [[ "$USING_DEMO_PASSWORD" == "true" ]]; then
  echo "Admin password: $ADMIN_PASSWORD"
else
  echo "Admin password: configured from ADMIN_PASSWORD (not displayed)."
fi
echo "Facility: $BRANCH_NAME ($BRANCH_CODE, $BRANCH_TIMEZONE)"
unset ADMIN_PASSWORD
