#!/usr/bin/env bash
#
# Starts or updates the stack from images already published to the registry.
# CI copies this file and the rest of deployments/ onto the server from the
# same commit that built those images, then runs it over SSH.
#
# By hand on the server, for a rollback or a restart:
#
#     IMAGE_TAG=sha-293a07e ./deploy.sh
#
# There is deliberately no git here. The server holds deployment files and
# nothing else — no source, no toolchain, no credential for the repository.

set -euo pipefail

if [[ -z ${IMAGE_TAG:-} ]]; then
	echo "IMAGE_TAG is not set (expected something like sha-293a07e)" >&2
	exit 1
fi

DEPLOYMENT_DIRECTORY="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Compose resolves env_file and bind-mount paths against the directory holding
# the compose file, so every relative path inside it stays correct.
compose=(
	docker compose
	--file "${DEPLOYMENT_DIRECTORY}/docker-compose.yml"
	--env-file "${DEPLOYMENT_DIRECTORY}/.env"
	--profile app
)

echo "deploying ${IMAGE_TAG}"

IMAGE_TAG="${IMAGE_TAG}" "${compose[@]}" pull
IMAGE_TAG="${IMAGE_TAG}" "${compose[@]}" up --detach

# Without this the disk fills with superseded image layers, and this is the one
# host where nobody is watching the disk.
docker image prune --force
