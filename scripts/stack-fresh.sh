#!/usr/bin/env bash
# Starts the containerized stack over from nothing, with a fixture:
#
#   scripts/stack-fresh.sh team
#
# It stops the stack and deletes its database and which fixture was seeded
# last, then brings the stack up on a new database and seeds the fixture
# named, as `mise run stack` does.
set -euo pipefail
cd "$(git rev-parse --show-toplevel 2>/dev/null || pwd)"

fixtures="solo team full"
fixture=${1:?"name a fixture: ${fixtures// /, }"}
case " $fixtures " in
*" $fixture "*) ;;
*)
  echo "stack-fresh: there is no fixture \"$fixture\"; the fixtures are ${fixtures// /, }" >&2
  exit 1
  ;;
esac

mise run image
project=${COMPOSE_PROJECT_NAME:-yoneda}
podman compose --profile stack --profile seed down
for volume in pgdata seed-state; do
  podman volume rm --force "${project}_${volume}" >/dev/null
done
echo "stack-fresh: the database is new; the fixture will be $fixture"

podman compose --profile stack up -d --wait
YONEDA_DEV_FIXTURE=$fixture podman compose --profile stack --profile seed run --rm seed
echo "yonedad is running in a container on http://127.0.0.1:${YONEDA_PORT:-8090} (logs: mise run stack:logs)"
