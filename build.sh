#!/usr/bin/env bash
# build.sh — convenience build for the openagent-go binary.
#
# Produces <name> (Go CLI/server with the interactive TUI built in as the
# `tui` subcommand). Built-in skills are bundled via //go:embed (no build
# tag needed) and the binary is stripped (-s -w, smaller). The binary's
# identity is set via ldflags (version.Name / version.Version).
#
# The TUI is pure Go (bubbletea), no longer a separate Rust binary — run
# `./<name> tui` to launch it.
#
# Usage:
#   ./build.sh                         # name=openagent (default)
#   OPENAGENT_BINARY_NAME=myagent ./build.sh
#
# Requires: Go (any recent). No Rust toolchain needed for the TUI; Rust is
# only used for the optional WASM plugin PDK (see examples/plugin/).
set -euo pipefail

NAME="${OPENAGENT_BINARY_NAME:-openagent}"
VERSION="${OPENAGENT_VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}"

# Public endpoints and allowlists are embedded at compile time (never hard-coded
# in Go source). Override any value via the matching OPENAGENT_* env var.
WECHAT_DEFAULT_BASE_URL="${OPENAGENT_WECHAT_DEFAULT_BASE_URL:-https://ilinkai.weixin.qq.com}"
WECHAT_CDN_BASE_URL="${OPENAGENT_WECHAT_CDN_BASE_URL:-https://novac2c.cdn.weixin.qq.com/c2c}"
WECOM_WS_ENDPOINT="${OPENAGENT_WECOM_WS_ENDPOINT:-wss://openws.work.weixin.qq.com}"
WECOM_QR_GENERATE_URL="${OPENAGENT_WECOM_QR_GENERATE_URL:-https://work.weixin.qq.com/ai/qc/generate}"
WECOM_QR_QUERY_URL="${OPENAGENT_WECOM_QR_QUERY_URL:-https://work.weixin.qq.com/ai/qc/query_result}"
WECOM_QR_CODE_PAGE="${OPENAGENT_WECOM_QR_CODE_PAGE:-https://work.weixin.qq.com/ai/qc/gen}"
TAVILY_URL="${OPENAGENT_TAVILY_URL:-https://api.tavily.com/search}"
TAVILY_SIGNUP_URL="${OPENAGENT_TAVILY_SIGNUP_URL:-https://tavily.com}"
TAVILY_PRICING_URL="${OPENAGENT_TAVILY_PRICING_URL:-https://tavily.com/pricing}"
BOCHA_URL="${OPENAGENT_BOCHA_URL:-https://api.bochaai.com/v1/web-search}"
BOCHA_SIGNUP_URL="${OPENAGENT_BOCHA_SIGNUP_URL:-https://open.bochaai.com}"
BROWSER_CFT_VERSION_URL="${OPENAGENT_BROWSER_CFT_VERSION_URL:-https://googlechromelabs.github.io/chrome-for-testing/last-known-good-versions.json}"
HUAWEI_CLOUD_PROVIDER_MIRROR="${OPENAGENT_HUAWEI_CLOUD_PROVIDER_MIRROR:-https://mirrors.huaweicloud.com/terraform/}"
HUAWEI_CLOUD_HOST_SUFFIXES="${OPENAGENT_HUAWEI_CLOUD_HOST_SUFFIXES:-.myhuaweicloud.com,.myhuaweicloud.cn,.myhuaweicloud.eu}"

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$REPO_ROOT"

echo "==> Building Go binary: $NAME (version $VERSION, embedded skills)"
# Built-in skills (skills/builtin/*) are bundled via //go:embed — no tag needed.
# -s -w: strip symbol table and DWARF debug info for a smaller binary.
# -trimpath -buildvcs=false: remove machine-specific paths for reproducible builds.
# -buildmode=pie on Linux: position-independent executable for ASLR hardening.
GO_BUILD_FLAGS=(-trimpath -buildvcs=false)
if [ "$(go env GOOS)" = "linux" ]; then
    GO_BUILD_FLAGS+=(-buildmode=pie)
fi
go build \
         "${GO_BUILD_FLAGS[@]}" \
         -ldflags "-s -w \
                   -X github.com/yusheng-g/openagent-go/version.Name=$NAME \
                   -X github.com/yusheng-g/openagent-go/version.Version=$VERSION \
                   -X github.com/yusheng-g/openagent-go/channel/wechat/protocol.DefaultBaseURL=$WECHAT_DEFAULT_BASE_URL \
                   -X github.com/yusheng-g/openagent-go/channel/wechat/protocol.CDNBaseURL=$WECHAT_CDN_BASE_URL \
                   -X github.com/yusheng-g/openagent-go/channel/wecom.wsEndpoint=$WECOM_WS_ENDPOINT \
                   -X github.com/yusheng-g/openagent-go/channel/wecom.qrGenerateURL=$WECOM_QR_GENERATE_URL \
                   -X github.com/yusheng-g/openagent-go/channel/wecom.qrQueryURL=$WECOM_QR_QUERY_URL \
                   -X github.com/yusheng-g/openagent-go/channel/wecom.qrCodePage=$WECOM_QR_CODE_PAGE \
                   -X github.com/yusheng-g/openagent-go/tool.tavilyURL=$TAVILY_URL \
                   -X github.com/yusheng-g/openagent-go/tool.tavilySignupURL=$TAVILY_SIGNUP_URL \
                   -X github.com/yusheng-g/openagent-go/tool.tavilyPricingURL=$TAVILY_PRICING_URL \
                   -X github.com/yusheng-g/openagent-go/tool.bochaURL=$BOCHA_URL \
                   -X github.com/yusheng-g/openagent-go/tool.bochaSignupURL=$BOCHA_SIGNUP_URL \
                   -X github.com/yusheng-g/openagent-go/tool.cftVersionURL=$BROWSER_CFT_VERSION_URL \
                   -X github.com/yusheng-g/openagent-go/cmd/mcp/iac-server/provider/huaweicloud.DefaultProviderMirror=$HUAWEI_CLOUD_PROVIDER_MIRROR \
                   -X github.com/yusheng-g/openagent-go/cmd/mcp/iac-server/provider/huaweicloud.huaweiCloudHostSuffixesCSV=$HUAWEI_CLOUD_HOST_SUFFIXES" \
         -o "$NAME" ./cmd/cli/

(
    cd "$REPO_ROOT"
    sha256sum "$NAME" > "$NAME.sha256"
    go run ./scripts/sbomgen/main.go \
        -name "$NAME" -version "$VERSION" -binary "$NAME" \
        -out "$NAME.sbom.json"
    sha256sum "$NAME.sbom.json" > "$NAME.sbom.json.sha256"
)

echo ""
echo "Built:"
echo "  $NAME    (serve/run/keyring + tui subcommand)"
echo "  $NAME.sha256"
echo "  $NAME.sbom.json"
echo "  $NAME.sbom.json.sha256"
echo ""
echo "Run:  $NAME tui"
echo "Sign (optional, requires cosign): scripts/sign-release.sh $NAME $NAME.sbom.json"
