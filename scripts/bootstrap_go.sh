#!/usr/bin/env bash
set -euo pipefail

# 说明：
# - 自动下载并安装 Go（包含 gofmt），避免手动拷贝
# - 安装位置：项目根目录下 .tools/go/<version>/go
# - 支持根据 CPU 架构自动选择 linux-amd64 / linux-arm64
# - 默认使用 go.dev 官方下载源；如你网络对 go.dev 不通，可自行改成镜像地址

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_VERSION="${GO_VERSION:-1.26.2}"

ARCH_RAW="$(uname -m)"
GO_ARCH=""
case "$ARCH_RAW" in
  x86_64|amd64) GO_ARCH="amd64" ;;
  aarch64|arm64) GO_ARCH="arm64" ;;
  *)
    echo "不支持的 CPU 架构：$ARCH_RAW"
    exit 1
    ;;
esac

OS="linux"
TARBALL="go${GO_VERSION}.${OS}-${GO_ARCH}.tar.gz"
# 可通过环境变量覆盖下载源（多个用逗号分隔）
# 例如：GO_BASE_URLS="https://mirrors.aliyun.com/golang,https://golang.google.cn/dl,https://go.dev/dl"
BASE_URLS_RAW="${GO_BASE_URLS:-https://go.dev/dl,https://golang.google.cn/dl,https://dl.google.com/go,https://mirrors.aliyun.com/golang}"
IFS=',' read -r -a BASE_URLS <<< "${BASE_URLS_RAW}"

INSTALL_DIR="${ROOT_DIR}/.tools/go/${GO_VERSION}"
GO_HOME="${INSTALL_DIR}/go"
GO_BIN="${GO_HOME}/bin/go"
GOFMT_BIN="${GO_HOME}/bin/gofmt"

mkdir -p "${INSTALL_DIR}"

if [[ -x "${GO_BIN}" && -x "${GOFMT_BIN}" ]]; then
  echo "Go 已存在：$("${GO_BIN}" version)"
  echo "${GO_BIN}"
  exit 0
fi

TMP_DIR="${ROOT_DIR}/.tools/tmp"
mkdir -p "${TMP_DIR}"
TARBALL_PATH="${TMP_DIR}/${TARBALL}"
SHA_PATH="${TMP_DIR}/${TARBALL}.sha256"

LOCAL_TARBALL_CANDIDATE="${ROOT_DIR}/${TARBALL}"

if [[ -f "${LOCAL_TARBALL_CANDIDATE}" ]]; then
  echo "检测到本地已存在安装包：${LOCAL_TARBALL_CANDIDATE}"
  cp -f "${LOCAL_TARBALL_CANDIDATE}" "${TARBALL_PATH}"
else
  echo "本地未发现安装包，将从网络下载（可在下载后再断网）"
fi

download() {
  local url="$1"
  local out="$2"
  if command -v curl >/dev/null 2>&1; then
    # 按你的约束：curl 结果先落文件
    curl -fL --retry 3 --connect-timeout 10 --max-time 600 -o "${out}" "${url}"
    return
  fi
  if command -v wget >/dev/null 2>&1; then
    wget -O "${out}" "${url}"
    return
  fi
  echo "缺少 curl/wget，无法下载"
  exit 1
}

if [[ ! -f "${TARBALL_PATH}" ]]; then
  ok=0
  for base in "${BASE_URLS[@]}"; do
    base="$(echo "$base" | xargs)" # trim
    [[ -z "$base" ]] && continue
    echo "尝试下载：${base}/${TARBALL}"
    if download "${base}/${TARBALL}" "${TARBALL_PATH}"; then
      ok=1
      BASE_URL_SELECTED="$base"
      break
    fi
  done
  if [[ "$ok" -ne 1 ]]; then
    echo "下载失败：请确认网络已开启，或手动把 ${TARBALL} 放到项目根目录"
    exit 1
  fi
else
  # 若使用本地包，则默认用第一个源作为 sha256 获取来源
  BASE_URL_SELECTED="$(echo "${BASE_URLS[0]}" | xargs)"
fi

# 可选：校验 sha256（若拉不到 sha 文件则跳过）
if download "${BASE_URL_SELECTED}/${TARBALL}.sha256" "${SHA_PATH}" 2>/dev/null; then
  if command -v sha256sum >/dev/null 2>&1; then
    echo "校验 sha256..."
    (cd "${TMP_DIR}" && sha256sum -c "${TARBALL}.sha256")
  else
    echo "未找到 sha256sum，跳过校验"
  fi
else
  echo "未获取到 sha256 文件，跳过校验"
fi

echo "解压安装到：${INSTALL_DIR}"
rm -rf "${GO_HOME}"
tar -xzf "${TARBALL_PATH}" -C "${INSTALL_DIR}"

echo "安装完成：$("${GO_BIN}" version)"
echo "${GO_BIN}"
