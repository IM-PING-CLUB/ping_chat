#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMMON_CFG="${COMMON_CFG:-${ROOT_DIR}/configs/common.yaml}"
CFG="${CFG:-${ROOT_DIR}/configs/message.yaml}"
SID="${SID:-1}"
PORT="${PORT:-8080}"

cd "${ROOT_DIR}"

exec go run ./apps/message/cmd \
  -common "${COMMON_CFG}" \
  -cfg "${CFG}" \
  -sid "${SID}" \
  -hp "${PORT}"
