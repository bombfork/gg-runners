#!/bin/bash
set -eo pipefail

source /home/docker/.bashrc

echo $PATH

if ! command -v curl >/dev/null 2>&1; then
  echo "you must have curl available at this point"
  exit 1
fi
echo "Checking for requirements"
if ! command -v jq >/dev/null 2>&1; then
  echo "you must have jq available at this point"
  exit 1
fi

echo "Checking common inputs"
[[ -z "${GH_OWNER}" ]] && {
  echo "you must provide a GH_OWNER environment variable."
  exit 1
}

[[ -z "${GH_LABELS}" ]] && {
  echo "you must provide a GH_LABELS environment variable."
  exit 1
}

[[ -z "${RUNNER_NAME}" ]] && {
  echo "you must provide a RUNNER_NAME environment variable."
  exit 1
}

echo "Checking if using a GH APP or PAT"
USE_GH_APP="true"
[[ -z "${GH_APP_ID}" ]] && USE_GH_APP="false"
echo "Found GH_APP_ID: ${USE_GH_APP}"
[[ -z "${GH_APP_INSTALLATION_ID}" ]] && USE_GH_APP="false"
echo "Found GH_APP_INSTALLATION_ID: ${USE_GH_APP}"
[[ -n "${GH_APP_PRIVATE_KEY}" ]] && {
  echo "Creating private key file from GH_APP_PRIVATE_KEY environment variable"
  echo "${GH_APP_PRIVATE_KEY}" | tee ./privkey.pem >/dev/null
}

[[ ! -f "./privkey.pem" ]] && USE_GH_APP="false"
echo "Found privkey.pem file: ${USE_GH_APP}"
if [[ "$USE_GH_APP" == "false" ]]; then
  [[ -z "$GH_TOKEN" ]] && {
    echo "You must either provide a GH_TOKEN environment variable or populate GH_APP_ID and GH_APP_INSTALLATION_ID environment variables and mount a /privkey.pem file to use a GH APP."
    exit 1
  }
fi

echo "Configuring the runner for a gh app : ${USE_GH_APP}"
if [[ "${USE_GH_APP}" == "true" ]]; then
  echo "Using the provided gh app credentials to get a registration token"
  current_time=$(date +%s)
  future_time=$((current_time + 600)) # 10 minutes from now
  JWT_HEADER='{"alg":"RS256","typ":"JWT"}'
  [[ "$DEBUG" == "true" ]] && {
    echo "JWT_HEADER: ${JWT_HEADER}"
  }
  JWT_PAYLOAD="{\"iss\":\"${GH_APP_ID}\",\"iat\":${current_time},\"exp\":${future_time}}"
  [[ "$DEBUG" == "true" ]] && {
    echo "JWT_PAYLOAD: ${JWT_PAYLOAD}"
  }
  JWT_HEADER_BASE64=$(echo -n "${JWT_HEADER}" | base64 | tr -d '=\n' | tr '/+' '_-')
  JWT_PAYLOAD_BASE64=$(echo -n "${JWT_PAYLOAD}" | base64 | tr -d '=\n' | tr '/+' '_-')
  JWT_SIGNATURE=$(echo -n "${JWT_HEADER_BASE64}.${JWT_PAYLOAD_BASE64}" | openssl dgst -sha256 -sign "./privkey.pem" | base64 | tr -d '=\n' | tr '/+' '_-')
  JWT="${JWT_HEADER_BASE64}.${JWT_PAYLOAD_BASE64}.${JWT_SIGNATURE}"
  [[ "$DEBUG" == "true" ]] && {
    echo "JWT: ${JWT}"
  }

  ACCESS_TOKEN_RESPONSE=$(curl -s -X POST \
    -H "Authorization: Bearer ${JWT}" \
    -H "Accept: application/vnd.github.v3+json" \
    "https://api.github.com/app/installations/${GH_APP_INSTALLATION_ID}/access_tokens")
  [[ "$DEBUG" == "true" ]] && {
    echo "ACCESS_TOKEN_RESPONSE: ${ACCESS_TOKEN_RESPONSE}"
  }
  GH_APP_TOKEN=$(echo "${ACCESS_TOKEN_RESPONSE}" | jq -r .token)

  if [[ -z "${GH_REPOSITORY}" ]]; then
    echo "Adding an organization runner"
    REG_TOKEN_RESPONSE=$(curl -s -X POST \
      -H "Authorization: token ${GH_APP_TOKEN}" \
      -H "Accept: application/vnd.github.v3+json" \
      "https://api.github.com/orgs/${GH_OWNER}/actions/runners/registration-token")
    [[ "$DEBUG" == "true" ]] && {
      echo "REG_TOKEN_RESPONSE: ${REG_TOKEN_RESPONSE}"
    }

    REG_TOKEN=$(echo "${REG_TOKEN_RESPONSE}" | jq -r .token)
    ./config.sh --unattended --url "https://github.com/${GH_OWNER}" --token "${REG_TOKEN}" --name "${RUNNER_NAME}" --labels "${GH_LABELS}" --ephemeral
  else
    echo "Adding a repository runner"
    REG_TOKEN_RESPONSE=$(curl -s -X POST \
      -H "Authorization: token ${GH_APP_TOKEN}" \
      -H "Accept: application/vnd.github.v3+json" \
      "https://api.github.com/repos/${GH_OWNER}/${GH_REPOSITORY}/actions/runners/registration-token")
    [[ "$DEBUG" == "true" ]] && {
      echo "REG_TOKEN_RESPONSE: ${REG_TOKEN_RESPONSE}"
    }

    REG_TOKEN=$(echo "${REG_TOKEN_RESPONSE}" | jq -r .token)
    ./config.sh --unattended --url "https://github.com/${GH_OWNER}/${GH_REPOSITORY}" --token "${REG_TOKEN}" --name "${RUNNER_NAME}" --labels "${GH_LABELS}" --ephemeral
  fi
else
  if [[ -z "${GH_REPOSITORY}" ]]; then
    echo "Adding an organization runner"
    REG_TOKEN_RESPONSE=$(curl -s -X POST \
      -H "Accept: application/vnd.github.v3+json" \
      -H "Authorization: token ${GH_TOKEN}" \
      "https://api.github.com/orgs/${GH_OWNER}/actions/runners/registration-token")
    [[ "$DEBUG" == "true" ]] && {
      echo "REG_TOKEN_RESPONSE: ${REG_TOKEN_RESPONSE}"
    }

    REG_TOKEN=$(echo "${REG_TOKEN_RESPONSE}" | jq -r .token)
    ./config.sh --unattended --url "https://github.com/${GH_OWNER}" --token "${REG_TOKEN}" --name "${RUNNER_NAME}" --labels "${GH_LABELS}" --ephemeral
  else
    echo "Adding a repository runner"
    REG_TOKEN_RESPONSE=$(curl -s -X POST \
      -H "Accept: application/vnd.github.v3+json" \
      -H "Authorization: token ${GH_TOKEN}" \
      "https://api.github.com/repos/${GH_OWNER}/${GH_REPOSITORY}/actions/runners/registration-token")
    [[ "$DEBUG" == "true" ]] && {
      echo "REG_TOKEN_RESPONSE: ${REG_TOKEN_RESPONSE}"
    }

    REG_TOKEN=$(echo "${REG_TOKEN_RESPONSE}" | jq -r .token)
    ./config.sh --unattended --url "https://github.com/${GH_OWNER}/${GH_REPOSITORY}" --token "${REG_TOKEN}" --name "${RUNNER_NAME}" --labels "${GH_LABELS}" --ephemeral
  fi
fi

cleanup() {
  echo "Removing runner..."
  ./config.sh remove --token "${REG_TOKEN}"
}

trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM

echo "Starting runner"
./run.sh &
wait $!
