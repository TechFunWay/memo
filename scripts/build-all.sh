#!/usr/bin/env bash
# 备忘录全平台桌面/服务器安装包构建（2026-12-25 起统一使用家族最新格式）：
#   techfunway-memo-v<版本>-linux-amd64.tar.gz
#   techfunway-memo-v<版本>-linux-arm64.tar.gz
#   techfunway-memo-v<版本>-macos-amd64.tar.gz
#   techfunway-memo-v<版本>-macos-arm64.tar.gz
#   techfunway-memo-v<版本>-windows-amd64.zip
# 规则：
#   1) Linux / macOS 一律 .tar.gz，只有 Windows 用 .zip；
#   2) 产物名以 techfunway-memo 开头、系统名写 macos（不写 darwin）；
#   3) 编译与前端暂存放到 tmp/，release/v<版本>/ 里只留最终压缩包，不留下解包后的文件夹。
set -euo pipefail

PROJECT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )/.." && pwd )"
cd "$PROJECT_DIR"

VERSION_RAW=$(grep -o 'AppVersion = "[^"]*"' backend/config/config.go | cut -d'"' -f2)
[ -z "$VERSION_RAW" ] && echo "❌ 无法获取版本号" && exit 1
VERSION="${VERSION_RAW#v}"
VERSION_TAG="v${VERSION}"

APP_NAME="techfunway-memo"
RELEASE_DIR="release/${VERSION_TAG}"
STAGE_ROOT="${PROJECT_DIR}/tmp/release-stage/${VERSION_TAG}"
GOCACHE_DIR="${GOCACHE:-${PROJECT_DIR}/tmp/gocache}"

cleanup() { rm -rf "${STAGE_ROOT}"; }
trap cleanup EXIT

echo "============================================"
echo "  多平台打包 ${VERSION_TAG}"
echo "============================================"

echo ""
echo "📦 编译前端..."
npm --prefix frontend run build

mkdir -p "${RELEASE_DIR}" "${STAGE_ROOT}" "${GOCACHE_DIR}"

echo ""
echo "🔨 编译平台..."
echo ""

for PLATFORM in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do
    GOOS="${PLATFORM%%/*}"
    GOARCH="${PLATFORM##*/}"
    # 产物文件名里的系统名：Go 的 GOOS 叫 darwin，但用户只认 macos。
    LABEL="${GOOS/darwin/macos}"
    OUTPUT_NAME="${APP_NAME}-${VERSION_TAG}-${LABEL}-${GOARCH}"
    echo -n "  📦 ${OUTPUT_NAME}... "

    STAGE="${STAGE_ROOT}/${OUTPUT_NAME}"
    mkdir -p "${STAGE}/www"

    BIN_NAME="memo"
    if [ "${GOOS}" = "windows" ]; then BIN_NAME="memo.exe"; fi
    (
        cd backend
        GOCACHE="${GOCACHE_DIR}" CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
            go build -trimpath -ldflags="-s -w" -o "${STAGE}/${BIN_NAME}" .
    )

    if [ "${GOOS}" = "windows" ]; then
        cat > "${STAGE}/start.bat" <<'EOF'
@echo off
cd /d "%~dp0"
memo.exe %*
EOF
    else
        cat > "${STAGE}/start.sh" <<'EOF'
#!/bin/bash
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"
chmod +x memo 2>/dev/null || true
./memo "$@"
EOF
        chmod +x "${STAGE}/start.sh" "${STAGE}/memo"
    fi

    cp -R frontend/dist/. "${STAGE}/www/"
    find "${STAGE}" -name ".DS_Store" -delete 2>/dev/null || true

    # 复制发布说明文档（如果存在）
    for doc in "${RELEASE_DIR}"/README-*.md; do
        [ -f "${doc}" ] && cp "${doc}" "${STAGE}/"
    done
    if [ -f "${RELEASE_DIR}/usage.html" ]; then
        cp "${RELEASE_DIR}/usage.html" "${STAGE}/"
    fi

    if [ "${GOOS}" = "windows" ]; then
        (cd "${STAGE_ROOT}" && rm -f "${PROJECT_DIR}/${RELEASE_DIR}/${OUTPUT_NAME}.zip" \
            && zip -qr "${PROJECT_DIR}/${RELEASE_DIR}/${OUTPUT_NAME}.zip" "${OUTPUT_NAME}" -x '*.DS_Store')
    else
        (cd "${STAGE_ROOT}" && rm -f "${PROJECT_DIR}/${RELEASE_DIR}/${OUTPUT_NAME}.tar.gz" \
            && COPYFILE_DISABLE=1 tar -czf "${PROJECT_DIR}/${RELEASE_DIR}/${OUTPUT_NAME}.tar.gz" --exclude='.DS_Store' "${OUTPUT_NAME}")
    fi
    rm -rf "${STAGE}"
    echo "✅"
done

# 目录说明与 README 引用的截图随测试包保留（截图始终是本机目录，不打 zip）。
if [ -f "${PROJECT_DIR}/scripts/RELEASE-README.txt" ]; then
    sed "s/{{VERSION}}/${VERSION}/g" "${PROJECT_DIR}/scripts/RELEASE-README.txt" > "${RELEASE_DIR}/RELEASE-README.txt"
fi
if [ -d "${PROJECT_DIR}/docs/screenshots" ]; then
    rm -rf "${RELEASE_DIR}/screenshots"
    mkdir -p "${RELEASE_DIR}/screenshots"
    cp "${PROJECT_DIR}/docs/screenshots/"* "${RELEASE_DIR}/screenshots/" 2>/dev/null || true
fi
[ -f "${PROJECT_DIR}/CHANGELOG.md" ] && cp "${PROJECT_DIR}/CHANGELOG.md" "${RELEASE_DIR}/CHANGELOG.md"

echo ""
echo "✅ 完成!"
ls -lh "${RELEASE_DIR}"/*.tar.gz "${RELEASE_DIR}"/*.zip | awk '{print "  " $NF " (" $5 ")"}'