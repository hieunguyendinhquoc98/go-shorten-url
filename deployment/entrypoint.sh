#!/bin/sh
set -e

RETRY=${MIGRATE_RETRY:-10}
SLEEP=${MIGRATE_SLEEP_SECONDS:-3}
PROJECT=${MIGRATE_PROJECT:-shortener}

attempt=1
while [ $attempt -le $RETRY ]; do
  set +e
  ./migrate --project "$PROJECT" --up true
  status=$?
  set -e
  [ $status -eq 0 ] && break
  [ $attempt -eq $RETRY ] && exit 1
  sleep "$SLEEP"
  attempt=$((attempt + 1))
done

exec ./app
