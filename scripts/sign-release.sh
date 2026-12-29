#!/usr/bin/env bash
# sign-release.sh — sign a built binary and its CycloneDX SBOM with cosign.
#
# Usage:
#   scripts/sign-release.sh <binary> [sbom]
#
# Authentication:
#   COSIGN_KEY=/path/to/key.pem  scripts/sign-release.sh ...   # key-based
#   (unset: cosign keyless OIDC, e.g. in a CI job with id-token: write)
set -euo pipefail

BIN="${1:?usage: sign-release.sh <binary> [sbom]}"
SBOM="${2:-$BIN.sbom.json}"

if ! command -v cosign >/dev/null 2>&1; then
    echo "cosign not found; install sigstore/cosign and retry" >&2
    exit 1
fi

args=(sign-blob --yes --bundle)
if [ -n "${COSIGN_KEY:-}" ]; then
    args+=(--key "$COSIGN_KEY")
fi

"$(command -v cosign)" "${args[@]}" "$BIN.sigstore.json" "$BIN"
echo "Signed binary: $BIN.sigstore.json"

if [ -f "$SBOM" ]; then
    "$(command -v cosign)" "${args[@]}" "$SBOM.sigstore.json" "$SBOM"
    echo "Signed SBOM: $SBOM.sigstore.json"
fi