#!/usr/bin/env bash
#
# Prepares a fresh Ubuntu host to run the stack. Run it as root on the server:
#
#     scp deployments/bootstrap.sh root@<host>:/root/
#     ssh root@<host> bash bootstrap.sh

set -euo pipefail

REPOSITORY_URL="${REPOSITORY_URL:-git@github.com:fuscoantonio/outsighter.git}"
INSTALL_DIRECTORY="${INSTALL_DIRECTORY:-/srv/outsighter}"
DEPLOY_USER="${DEPLOY_USER:-deploy}"

SECRETS_FILE="${INSTALL_DIRECTORY}/deployments/env/secrets.env"
COMPOSE_ENVIRONMENT_FILE="${INSTALL_DIRECTORY}/deployments/.env"

announce() {
	printf '\n==> %s\n' "$*"
}

as_deploy_user() {
	runuser -u "${DEPLOY_USER}" -- "$@"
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
apt-get install --yes --quiet git curl openssl ca-certificates unattended-upgrades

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
DEPLOY_KEY_PATH="${DEPLOY_HOME}/.ssh/id_ed25519"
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

announce "preparing ${INSTALL_DIRECTORY}"
install -d -o "${DEPLOY_USER}" -g "${DEPLOY_USER}" "${INSTALL_DIRECTORY}"

if [[ ! -f ${DEPLOY_KEY_PATH} ]]; then
	as_deploy_user ssh-keygen -t ed25519 -N "" \
		-C "${DEPLOY_USER}@$(hostname)" -f "${DEPLOY_KEY_PATH}"
fi

# Trust-on-first-use would leave the very first clone unauthenticated. This is
# still keyscan rather than a pinned key, so compare it once against the
# fingerprints GitHub publishes at
# https://docs.github.com/authentication/keeping-your-account-secure/githubs-ssh-key-fingerprints
if ! as_deploy_user test -f "${DEPLOY_HOME}/.ssh/known_hosts" ||
	! grep --quiet github.com "${DEPLOY_HOME}/.ssh/known_hosts" 2>/dev/null; then
	ssh-keyscan github.com >> "${DEPLOY_HOME}/.ssh/known_hosts" 2>/dev/null
	chown "${DEPLOY_USER}:${DEPLOY_USER}" "${DEPLOY_HOME}/.ssh/known_hosts"
fi

if [[ ! -d ${INSTALL_DIRECTORY}/.git ]]; then
	announce "cloning ${REPOSITORY_URL}"
	if ! as_deploy_user git clone "${REPOSITORY_URL}" "${INSTALL_DIRECTORY}"; then
		cat <<-MESSAGE

		The clone failed. On a first run this is almost always because GitHub
		does not know this host yet. Add the key below as a read-only deploy
		key, then run this script again — nothing already done will repeat.

		    https://github.com/fuscoantonio/outsighter/settings/keys/new

		$(cat "${DEPLOY_KEY_PATH}.pub")

		MESSAGE
		exit 1
	fi
fi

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
	Two values still need filling in by hand, both already generated as empty:

	    ${SECRETS_FILE}
	        GEMINI_API_KEY

	    ${COMPOSE_ENVIRONMENT_FILE}
	        CLOUDFLARE_TUNNEL_TOKEN   (Zero Trust -> Networks -> Tunnels)

	Then bring it up:

	    sudo -u ${DEPLOY_USER} ${INSTALL_DIRECTORY}/deployments/deploy.sh

	For CI to deploy on its own, add these repository secrets:

	    VPS_HOST          $(hostname --all-ip-addresses | awk '{print $1}')
	    VPS_SSH_KEY       a private key whose public half is in ${DEPLOY_HOME}/.ssh/authorized_keys
	    VPS_KNOWN_HOSTS   $(ssh-keyscan -t ed25519 localhost 2>/dev/null | sed "s/^localhost/<host>/")
MESSAGE
