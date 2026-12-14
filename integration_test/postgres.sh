#!/usr/bin/env bash
#
# Runs pgbench, takes two collector snapshots, and checks the second one for
# collector errors, for the table excluded by IGNORE_SCHEMA_REGEXP, and against
# the expected query fingerprints and normalized queries in <test>.expected.
#
# Usage: ./postgres.sh pg12|pg13|pg14|pg15|pg16|pg17|pg18|pg19|citus

TEST_NAME=$1
# shellcheck source=lib.sh
source "$(dirname "$0")/lib.sh"

snapshot_env=()

pgbench() {
  docker exec "$CONTAINER" pgbench -U postgres postgres "$@"
}

snapshot() {
  docker exec \
    --env DB_USERNAME=postgres --env PGA_API_KEY=dummy --env PGA_DISABLE_ACTIVITY=1 \
    --env IGNORE_SCHEMA_REGEXP=pgbench_history \
    ${snapshot_env[@]+"${snapshot_env[@]}"} \
    "$CONTAINER" pganalyze-collector --dry-run --force-state-update -v
}

# Queries affected by the Postgres 18 change to query IDs, which identify
# relations by their alias (or name, if there is no alias) instead of by OID,
# and thus ignore the schema. The collector's fingerprints need to follow how
# the server's query IDs group these.
#
# pg_stat_statements keeps the text of the first query it sees for a query ID,
# so the order matters. Avoid queries that share a query ID with any query
# pgbench runs.
fingerprint_queries() {
  local queries=(
    # Same query ID on all versions, but the schema only affects the
    # fingerprint before Postgres 18
    "SELECT tid FROM public.pgbench_tellers WHERE bid = 1"
    "SELECT tid FROM pgbench_tellers WHERE bid = 1"
    # Same query ID on Postgres 18+, since the alias is the same
    "SELECT count(*) FROM pgbench_accounts AS x"
    "SELECT count(*) FROM pgbench_tellers AS x"
    # Same query ID before Postgres 18, since the relation is the same
    "SELECT t.tid FROM pgbench_tellers AS t WHERE t.tbalance > 0"
    "SELECT t2.tid FROM pgbench_tellers AS t2 WHERE t2.tbalance > 0"
  )
  local query
  for query in "${queries[@]}"; do
    docker exec "$CONTAINER" psql -U postgres postgres -q -o /dev/null -c "$query"
  done
}

# Prints each query in the given snapshot as its fingerprint in hex, followed by
# its normalized text as a JSON string
query_fingerprints() {
  local fingerprint query
  jq -r '.queryReferences as $refs | .queryInformations[]
    | [$refs[.queryIdx // 0].fingerprint, (.normalizedQuery | tojson)] | join("\t")' "$1" \
    | while IFS=$'\t' read -r fingerprint query; do
        printf '%s %s\n' "$(printf '%s' "$fingerprint" | base64 -d | od -An -v -tx1 | tr -d ' \n')" "$query"
      done
}

case $TEST_NAME in
  citus) base_image=citusdata/citus:12.1 ;;
  pg*) base_image=postgres:${TEST_NAME#pg} ;;
  *) fail "unknown test" ;;
esac

build_image -f Dockerfile.test-postgres --build-arg BASE_IMAGE="$base_image"
start_container postgres -c pg_stat_statements.track_utility=off
wait_for_postgres

pgbench -i
if [[ $TEST_NAME == citus ]]; then
  docker exec -i "$CONTAINER" psql -U postgres postgres < citus-pgbench-ddl.sql
  # Citus is installed per database, so schema collection must also work for
  # databases on the same server that don't have it
  docker exec "$CONTAINER" psql -U postgres -c "CREATE DATABASE non_citus"
  docker exec "$CONTAINER" psql -U postgres non_citus -c "CREATE TABLE non_citus_table (id int PRIMARY KEY)"
  snapshot_env+=(--env DB_ALL_NAMES=1)
fi
pgbench
fingerprint_queries
snapshot > "${TEST_NAME}_1.json"
pgbench
fingerprint_queries
snapshot > "${TEST_NAME}_2.json"

result="${TEST_NAME}_2.json"

errors=$(jq '.collectorErrors' "$result")
if [[ $errors != null ]]; then
  fail "unexpected collector errors: $errors"
fi

relations=$(jq '.relationReferences' "$result")
if [[ $relations == *pgbench_history* ]]; then
  fail "failed to ignore table according to IGNORE_SCHEMA_REGEXP=pgbench_history: $relations"
fi

if [[ $TEST_NAME == citus ]]; then
  {
    # Shard names end in a generated shard ID. Fingerprints already ignore it,
    # but the query text kept by pg_stat_statements depends on which shard
    # pg_stat_statements saw first.
    query_fingerprints "$result" \
      | sed -E 's/(pgbench_[a-z]+)_[0-9]+/\1_XXXXX/g' \
      | sort --version-sort -f -k2
    jq '.relationReferences[].relationName' "$result" | sort
  } > "$TEST_NAME.out"
else
  query_fingerprints "$result" | sort --version-sort -f -k2 > "$TEST_NAME.out"
fi
diff -Naur "$TEST_NAME.expected" "$TEST_NAME.out"

echo "$TEST_NAME: success"
