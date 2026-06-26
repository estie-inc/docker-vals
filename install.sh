#!/usr/bin/env bash
set -euo pipefail

REPO="estie-inc/docker-vals"
PLUGIN_DIR="${HOME}/.docker/cli-plugins"

detect_platform() {
  local os arch
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  arch=$(uname -m)
  case "$arch" in
    x86_64)  arch="amd64" ;;
    aarch64) arch="arm64" ;;
  esac
  echo "${os}-${arch}"
}

latest_version() {
  curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
    | grep '"tag_name"' | cut -d'"' -f4
}

PLATFORM=$(detect_platform)
VERSION=${1:-$(latest_version)}

echo "Installing docker-vals ${VERSION} (${PLATFORM})..."

URL="https://github.com/${REPO}/releases/download/${VERSION}/docker-vals-${PLATFORM}"

mkdir -p "${PLUGIN_DIR}"
curl -fsSL "${URL}" -o "${PLUGIN_DIR}/docker-vals"
chmod +x "${PLUGIN_DIR}/docker-vals"

echo "Installed to ${PLUGIN_DIR}/docker-vals"
docker vals docker-cli-plugin-metadata
