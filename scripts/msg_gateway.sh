#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMMON_CFG="${COMMON_CFG:-${ROOT_DIR}/configs/common.yaml}"
CFG="${CFG:-${ROOT_DIR}/configs/msg_gateway.yaml}"
SID="${SID:-1}"
PORT="${PORT:-8081}"

cd "${ROOT_DIR}"

exec go run ./apps/msg_gateway/cmd \
  -common "${COMMON_CFG}" \
  -cfg "${CFG}" \
  -sid "${SID}" \
  -hp "${PORT}"
