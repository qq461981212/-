#!/usr/bin/env bash
set -euo pipefail

# 说明：
# - 一键：安装 Go -> gofmt -> 拉依赖 -> go test
# - 网络受限时可使用 GOPROXY；若 sumdb 访问不通，可临时关闭校验（GOSUMDB=off）

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_VERSION="${GO_VERSION:-1.26.2}"

# 先确保 Go 已安装（会自动下载/或使用本地安装包）
GO_VERSION="${GO_VERSION}" bash "${ROOT_DIR}/scripts/bootstrap_go.sh" >/dev/null

GO_BIN="${ROOT_DIR}/.tools/go/${GO_VERSION}/go/bin/go"
GOFMT_BIN="${ROOT_DIR}/.tools/go/${GO_VERSION}/go/bin/gofmt"

echo "使用 Go：$("${GO_BIN}" version)"

echo "==> gofmt"
"${GOFMT_BIN}" -w $(find "${ROOT_DIR}/backend" -name '*.go')

cd "${ROOT_DIR}/backend"

# 默认走国内代理，避免 proxy.golang.org 超时
export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"
# 如你希望严格校验，可把 GOSUMDB=off 去掉；但部分网络环境下会因为 sumdb 超时导致无法下载
export GOSUMDB="${GOSUMDB:-off}"

echo "==> go mod tidy"
"${GO_BIN}" mod tidy

echo "==> go test"
"${GO_BIN}" test ./...

echo "完成"
