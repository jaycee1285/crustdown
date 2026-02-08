#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")" && pwd)"

# Version from flake.nix
VERSION=$(grep -oP 'version\s*=\s*"\K[^"]+' "$REPO_ROOT/flake.nix" | head -1)
TAG="v${VERSION}"
APP_NAME="crustdown"
ARCH="$(uname -m)"
PLATFORM="$(uname -s | tr '[:upper:]' '[:lower:]')"
TARBALL="${APP_NAME}-${TAG}-${PLATFORM}-${ARCH}.tar.xz"

echo "==> Building ${APP_NAME} ${TAG} (${PLATFORM}/${ARCH})"

cd "$REPO_ROOT"
nix build

NIX_RESULT="$REPO_ROOT/result"
if [[ ! -f "$NIX_RESULT/bin/${APP_NAME}" ]]; then
  echo "ERROR: nix build output not found at ${NIX_RESULT}/bin/${APP_NAME}"
  exit 1
fi

STAGING=$(mktemp -d)
trap "rm -rf $STAGING" EXIT

mkdir -p "$STAGING/bin"
cp "$NIX_RESULT/bin/${APP_NAME}" "$STAGING/bin/${APP_NAME}"
chmod +x "$STAGING/bin/${APP_NAME}"

echo "==> Creating ${TARBALL}"
tar -cJf "$REPO_ROOT/$TARBALL" -C "$STAGING" bin

echo "==> Uploading to GitHub release ${TAG}"
if gh release view "$TAG" --repo jaycee1285/crustdown &>/dev/null; then
  gh release upload "$TAG" "$REPO_ROOT/$TARBALL" --repo jaycee1285/crustdown --clobber
else
  gh release create "$TAG" "$REPO_ROOT/$TARBALL" \
    --repo jaycee1285/crustdown \
    --title "${APP_NAME} ${TAG}" \
    --notes "${APP_NAME} ${TAG}" \
    --latest
fi

echo "==> Done! https://github.com/jaycee1285/crustdown/releases/tag/${TAG}"
