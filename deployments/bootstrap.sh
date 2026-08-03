#!/usr/bin/env bash
#
# Prepares a fresh Ubuntu host to run the stack. Run it as root on the server:
#
#     scp deployments/bootstrap.sh root@<host>:/root/
#     ssh root@<host> bash bootstrap.sh

set -euo pipefail

INSTALL_DIRECTORY="${INSTALL_DIRECTORY:-/srv/outsighter}"
DEPLOY_USER="${DEPLOY_USER:-deploy}"

SECRETS_FILE="${INSTALL_DIRECTORY}/deployments/env/secrets.env"
COMPOSE_ENVIRONMENT_FILE="${INSTALL_DIRECTORY}/deployments/.env"

announce() {
	printf '\n==> %s\n' "$*"
}

# Secrets are provisioned one key at a time rather than one file at a time, so
# that adding a database later means adding a line below and re-running. A
# missing key is not harmless: cmd/migrate falls back to the database name and
# runs ALTER ROLE with it, so an absent *_DATABASE_PASSWORD silently downgrades
# a generated password to a dictionary word on the next deploy.
#
# Existing values are never touched. Rotating one stays a deliberate act:
# delete the line and re-run.
ensure_secret() {
	local path="$1" key="$2" value="${3:-}"

	if [[ ! -f ${path} ]]; then
		install -m 600 -o "${DEPLOY_USER}" -g "${DEPLOY_USER}" /dev/null "${path}"
	fi

	if ! grep --quiet "^${key}=" "${path}"; then
		printf '%s=%s\n' "${key}" "${value}" >> "${path}"
		printf '    added %s\n' "${key}"
	fi
}

# Hex, so the value drops into a postgres:// DSN without any escaping.
generated_password() {
	openssl rand -hex 32
}

if [[ ${EUID} -ne 0 ]]; then
	echo "bootstrap must run as root on the server" >&2
	exit 1
fi

announce "installing packages"
export DEBIAN_FRONTEND=noninteractive
apt-get update --quiet
# unattended-upgrades is the one thing here that keeps working with no further
# attention, which matters on a box nobody logs into for weeks at a time.
apt-get install --yes --quiet curl openssl ca-certificates rsync unattended-upgrades

announce "creating the ${DEPLOY_USER} user"
if ! id --user "${DEPLOY_USER}" >/dev/null 2>&1; then
	adduser --disabled-password --gecos "" "${DEPLOY_USER}"
fi
usermod --append --groups sudo "${DEPLOY_USER}"

# Ask the account where its home is rather than assuming /home/<user>. It is
# the right answer today, but this way an existing account, a different distro
# default, or a DEPLOY_USER override cannot silently write keys to a path
# nothing reads.
DEPLOY_HOME="$(getent passwd "${DEPLOY_USER}" | cut --delimiter=: --fields=6)"
if [[ -z ${DEPLOY_HOME} || ! -d ${DEPLOY_HOME} ]]; then
	echo "${DEPLOY_USER} has no usable home directory" >&2
	exit 1
fi

# Reuse the key that got you into this shell rather than minting a second one:
# one fewer secret to keep track of, and no window where the account exists but
# is unreachable.
if [[ -f /root/.ssh/authorized_keys ]]; then
	install -d -m 700 -o "${DEPLOY_USER}" -g "${DEPLOY_USER}" "${DEPLOY_HOME}/.ssh"
	install -m 600 -o "${DEPLOY_USER}" -g "${DEPLOY_USER}" \
		/root/.ssh/authorized_keys "${DEPLOY_HOME}/.ssh/authorized_keys"
fi

announce "installing docker"
if ! command -v docker >/dev/null 2>&1; then
	curl --fail --silent --show-error --location https://get.docker.com | sh
fi
usermod --append --groups docker "${DEPLOY_USER}"

# Only the directories are made here. The deployment files themselves —
# compose, the env files, the observability configs — are copied in by CI from
# the same commit that built the images, so this box never needs the source,
# a git client, or a credential for the repository.
announce "preparing ${INSTALL_DIRECTORY}"
install -d -o "${DEPLOY_USER}" -g "${DEPLOY_USER}" \
	"${INSTALL_DIRECTORY}" \
	"${INSTALL_DIRECTORY}/deployments" \
	"${INSTALL_DIRECTORY}/deployments/env"

# The postgres image only reads POSTGRES_PASSWORD when it initialises an empty
# data directory. Generating one now, before the first start, is the difference
# between a real password and being stuck with the default forever.
if docker volume ls --quiet --filter name=postgres-data | grep --quiet .; then
	announce "WARNING: a postgres volume already exists"
	cat <<-MESSAGE
	The superuser password below will NOT be applied — the image ignores it
	once the data directory exists. Either set it by hand with
	    docker exec -it postgres psql -U postgres -c "ALTER USER postgres PASSWORD '...'"
	or, if there is no data worth keeping yet, remove the volume and re-run.
	MESSAGE
fi

announce "provisioning secrets"

# What the services read once they are running. One line per database; the key
# is the uppercased database name plus _DATABASE_PASSWORD.
ensure_secret "${SECRETS_FILE}" GEMINI_API_KEY
ensure_secret "${SECRETS_FILE}" COLLECTION_DATABASE_PASSWORD "$(generated_password)"
ensure_secret "${SECRETS_FILE}" EVENTS_DATABASE_PASSWORD "$(generated_password)"

# What Compose itself has to interpolate while building the stack, which is a
# different job from the above and so a different file.
ensure_secret "${COMPOSE_ENVIRONMENT_FILE}" CLOUDFLARE_TUNNEL_TOKEN
ensure_secret "${COMPOSE_ENVIRONMENT_FILE}" POSTGRES_PASSWORD "$(generated_password)"

announce "done"
cat <<-MESSAGE
	Two values still need filling in by hand, both created empty:

	    ${SECRETS_FILE}
	        GEMINI_API_KEY

	    ${COMPOSE_ENVIRONMENT_FILE}
	        CLOUDFLARE_TUNNEL_TOKEN   (Zero Trust -> Networks -> Tunnels)

	Nothing else is needed on this box. Run the deploy workflow and CI will
	copy the deployment files across and start the stack.

	Add these repository secrets first:

	    VPS_HOST          $(hostname --all-ip-addresses | awk '{print $1}')
	    VPS_SSH_KEY       a private key whose public half is in ${DEPLOY_HOME}/.ssh/authorized_keys
	    VPS_KNOWN_HOSTS   $(ssh-keyscan -t ed25519 localhost 2>/dev/null | sed "s/^localhost/<host>/")
MESSAGE
