#!/usr/bin/env bash
#
# Moves the running stack onto a given revision. CI calls this over SSH once
# images are published, and it works by hand for a rollback:
#
#     ./deployments/deploy.sh              # whatever origin/main points at
#     ./deployments/deploy.sh 293a07e      # back to a known-good commit
#
# Code and images move together: the image tag is derived from the commit being
# checked out, which is the same sha- tag the publish job pushes. That is what
# keeps a rollback down to one argument.

set -euo pipefail

GIT_REVISION="${1:-origin/main}"

REPOSITORY_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${REPOSITORY_ROOT}"

git fetch --prune origin

RESOLVED_COMMIT="$(git rev-parse --verify "${GIT_REVISION}^{commit}")"
# Detached on purpose. This checkout tracks whatever was last deployed, which
# is not the same thing as a branch and should not pretend to be one.
git checkout --detach --quiet "${RESOLVED_COMMIT}"

# docker/metadata-action tags each image sha-<first seven of the commit>.
export IMAGE_TAG="${IMAGE_TAG:-sha-${RESOLVED_COMMIT:0:7}}"

compose=(
	docker compose
	--file deployments/docker-compose.yml
	--env-file deployments/.env
	--profile app
)

echo "deploying ${RESOLVED_COMMIT:0:7} (images: ${IMAGE_TAG})"

"${compose[@]}" pull
"${compose[@]}" up --detach

# Without this the disk fills with superseded image layers, and this is the one
# host where nobody is watching the disk.
docker image prune --force
