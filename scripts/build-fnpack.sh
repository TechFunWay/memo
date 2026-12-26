#!/bin/bash
# ---- 飞牛打包签名（统一口径，源自父仓库 fnos-signing/README.md）----
# 有开发者证书 -> 签名打包；无证书 -> --nosign 打调试包(不能上架)；旧版 fnpack 无 cert 子命令 -> 原样构建。
fnpack_build() {
  if ! fnpack cert --help >/dev/null 2>&1; then
    fnpack build
    return
  fi
  if fnpack cert status 2>&1 | grep -qi 'not configured'; then
    echo "⚠️  本机未导入飞牛开发者证书，改用 --nosign 打调试包（此包不能提交上架）" >&2
    fnpack build --nosign
  else
    fnpack build
  fi
}


set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_DIR"
# fnos-osmin-gate：飞牛统一网关强制要求 os_min_version ≥ 1.1.3100（2026-12-21 审核驳回，防再犯）
python3 - <<'FNOSOSMINGATE'
import re, sys
m = re.search(r'^os_min_version\s*=\s*(\S+)', open('fnpack/manifest', encoding='utf-8').read(), re.M)
v = m.group(1) if m else ''
try:
    ok = tuple(int(x) for x in v.split('.')) >= (1, 1, 3100)
except ValueError:
    ok = False
if not ok:
    sys.exit('错误：os_min_version=%s 低于统一网关要求的 1.1.3100，飞牛上架会被审核驳回' % (v or '缺失'))
FNOSOSMINGATE

VERSION_RAW=$(grep -o 'AppVersion = "[^"]*"' backend/config/config.go | cut -d'"' -f2)
[ -z "$VERSION_RAW" ] && echo "❌ 无法获取版本号" && exit 1
VERSION="${VERSION_RAW#v}"
APP_NAME="techfunway-memo"
RELEASE_DIR="release/v${VERSION}"
GOCACHE_DIR="${GOCACHE:-/tmp/memo-fnos-go-cache}"
WORK_DIR=$(mktemp -d "${TMPDIR:-/tmp}/memo-fnpack.XXXXXX")
trap 'rm -rf "$WORK_DIR"' EXIT

command -v fnpack >/dev/null 2>&1 || { echo "❌ 未找到 fnpack"; exit 1; }
mkdir -p "$RELEASE_DIR"

echo "============================================"
echo "  仅构建飞牛 fnOS 安装包 v${VERSION}"
echo "============================================"

echo "📦 构建飞牛前端..."
VITE_FNOS_APP=false VITE_BASE_PATH="/" npm --prefix frontend run build
cp -R frontend/dist "${WORK_DIR}/direct-web"
VITE_FNOS_APP=true VITE_BASE_PATH="/app/${APP_NAME}/" npm --prefix frontend run build
cp -R frontend/dist "${WORK_DIR}/gateway-web"

build_fnpack() {
    local arch=$1 platform=$2 label=$3
    local binary="${WORK_DIR}/memo-linux-${arch}"
    local package_dir="${WORK_DIR}/package-${arch}"

    echo "🔨 编译 linux/${arch}..."
    (
        cd backend
        GOCACHE="$GOCACHE_DIR" CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
            go build -trimpath -ldflags="-s -w" -o "$binary" .
    )

    mkdir -p "$package_dir"
    cp -R fnpack/. "$package_dir/"
    rm -rf "$package_dir/app/server" "$package_dir/app/www"
    mkdir -p "$package_dir/app/server" "$package_dir/app/www"
    cp "$binary" "$package_dir/app/server/memo"
    chmod +x "$package_dir/app/server/memo"
    cp -R "${WORK_DIR}/direct-web/." "$package_dir/app/www/"
    mkdir -p "$package_dir/app/ui"
    cp -R "${WORK_DIR}/gateway-web/." "$package_dir/app/ui/"
    sed -e "s/^version.*/version               = ${VERSION}/" \
        -e "s/^platform.*/platform              = ${platform}/" \
        "$package_dir/manifest" > "$package_dir/manifest.tmp"
    mv "$package_dir/manifest.tmp" "$package_dir/manifest"
    find "$package_dir" -name '.DS_Store' -delete

    (cd "$package_dir" && fnpack_build)
    local pkg_arch="$arch"
    [ "$arch" = "amd64" ] && pkg_arch="x86"
    mv "$package_dir/${APP_NAME}.fpk" "$RELEASE_DIR/${APP_NAME}_v${VERSION}_${pkg_arch}.fpk"
    echo "✅ ${APP_NAME}_v${VERSION}_${pkg_arch}.fpk"
}

build_fnpack arm64 arm fnos-arm64
build_fnpack amd64 x86 fnos-x86

echo "✅ 飞牛安装包已输出到 ${RELEASE_DIR}/"
ls -lh "$RELEASE_DIR"/*.fpk