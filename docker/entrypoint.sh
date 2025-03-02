#!/bin/bash

echo "Activating mise"
eval "$(/usr/local/bin/mise activate bash)"

echo "Adding runner"

if [[ -z "${RUNNER_NAME}" ]]; then
  RUNNER_SUFFIX=$(mktemp -u XXXXX | tr '[:upper:]' '[:lower:]')
  RUNNER_NAME="docker-${RUNNER_SUFFIX}"
fi

cd /home/docker/actions-runner || exit 1

if [[ -z "$GH_REPOSITORY" ]]; then
  REG_TOKEN=$(curl -sX POST -H "Accept: application/vnd.github.v3+json" -H "Authorization: token ${GH_TOKEN}" "https://api.github.com/orgs/${GH_OWNER}/actions/runners/registration-token" | jq .token --raw-output)
  ./config.sh --unattended --url "https://github.com/${GH_OWNER}" --token "${REG_TOKEN}" --name "${RUNNER_NAME}" --labels "${GH_LABELS}" --ephemeral
else
  REG_TOKEN=$(curl -sX POST -H "Accept: application/vnd.github.v3+json" -H "Authorization: token ${GH_TOKEN}" "https://api.github.com/repos/${GH_OWNER}/${GH_REPOSITORY}/actions/runners/registration-token" | jq .token --raw-output)
  ./config.sh --unattended --url "https://github.com/${GH_OWNER}/${GH_REPOSITORY}" --token "${REG_TOKEN}" --name "${RUNNER_NAME}" --labels "${GH_LABELS}" --ephemeral
fi

cleanup() {
  echo "Removing runner..."
  ./config.sh remove --token "${REG_TOKEN}"
}

trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM

./run.sh &
wait $!
