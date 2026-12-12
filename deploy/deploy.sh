#!/usr/bin/env bash
set -Eeuo pipefail

readonly compose_file="${GITHUB_WORKSPACE}/deploy/docker-compose.yml"
readonly project_name="familyplace-${FAMILYPLACE_ENVIRONMENT}"
readonly env_file="${RUNNER_TEMP}/familyplace-${FAMILYPLACE_ENVIRONMENT}.env"

require_variable() {
  local name="$1"
  if [[ -z "${!name:-}" ]]; then
    echo "Missing required variable: ${name}" >&2
    exit 1
  fi
}

require_variable FAMILYPLACE_IMAGE
require_variable FAMILYPLACE_IMAGE_TAG
require_variable FAMILYPLACE_ENVIRONMENT
require_variable FAMILYPLACE_PORT
require_variable FAMILYPLACE_BASE_URL
require_variable POSTGRES_PASSWORD
require_variable FAMILYPLACE_SESSION_SECRET
require_variable GHCR_USERNAME
require_variable GHCR_PASSWORD

umask 077
cat > "${env_file}" <<EOF
FAMILYPLACE_IMAGE=${FAMILYPLACE_IMAGE}
FAMILYPLACE_IMAGE_TAG=${FAMILYPLACE_IMAGE_TAG}
FAMILYPLACE_ENVIRONMENT=${FAMILYPLACE_ENVIRONMENT}
FAMILYPLACE_PORT=${FAMILYPLACE_PORT}
FAMILYPLACE_BASE_URL=${FAMILYPLACE_BASE_URL}
POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
FAMILYPLACE_SESSION_SECRET=${FAMILYPLACE_SESSION_SECRET}
FAMILYPLACE_GOOGLE_CLIENT_ID=${FAMILYPLACE_GOOGLE_CLIENT_ID:-}
FAMILYPLACE_GOOGLE_CLIENT_SECRET=${FAMILYPLACE_GOOGLE_CLIENT_SECRET:-}
FAMILYPLACE_SMTP_HOST=${FAMILYPLACE_SMTP_HOST:-}
FAMILYPLACE_SMTP_PORT=${FAMILYPLACE_SMTP_PORT:-}
FAMILYPLACE_SMTP_USERNAME=${FAMILYPLACE_SMTP_USERNAME:-}
FAMILYPLACE_SMTP_PASSWORD=${FAMILYPLACE_SMTP_PASSWORD:-}
FAMILYPLACE_SMTP_FROM=${FAMILYPLACE_SMTP_FROM:-}
EOF

compose() {
  docker compose --project-name "${project_name}" --env-file "${env_file}" -f "${compose_file}" "$@"
}

echo "${GHCR_PASSWORD}" | docker login ghcr.io --username "${GHCR_USERNAME}" --password-stdin

compose pull
compose run --rm migration
compose up -d --remove-orphans app db

for attempt in {1..30}; do
  if curl --fail --silent --show-error "http://127.0.0.1:${FAMILYPLACE_PORT}/health/ready" >/dev/null; then
    echo "FamilyPlace is healthy."
    exit 0
  fi
  sleep 2
done

echo "FamilyPlace health check failed." >&2
exit 1
