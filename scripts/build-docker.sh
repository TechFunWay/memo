#!/bin/bash

set -e

PROJECT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )/.." && pwd )"
cd "$PROJECT_DIR"

VERSION_RAW=$(grep -o 'AppVersion = "[^"]*"' backend/config/config.go | cut -d'"' -f2)
[ -z "$VERSION_RAW" ] && echo "❌ 无法获取版本号" && exit 1
VERSION="${VERSION_RAW#v}"

APP_NAME="techfunway-memo"
IMAGE_NAME="techfunways/memo"
RELEASE_DIR="release/v${VERSION}"

LINUX_TAR_AMD64="${RELEASE_DIR}/${APP_NAME}-v${VERSION}-linux-amd64.tar.gz"
LINUX_TAR_ARM64="${RELEASE_DIR}/${APP_NAME}-v${VERSION}-linux-arm64.tar.gz"
[ ! -f "${LINUX_TAR_AMD64}" ] && echo "❌ 请先运行 ./scripts/build-all.sh" && exit 1

echo "============================================"
echo "  Docker 多平台镜像构建 v${VERSION}"
echo "============================================"

# 清理旧镜像
docker rmi $(docker images "${IMAGE_NAME}" -q) 2>/dev/null || true

# 删除 .DS_Store
find "${RELEASE_DIR}" -name ".DS_Store" -delete 2>/dev/null || true

# 容器引擎上下文：可用 DOCKER_CONTEXT 指定，默认沿用当前上下文（OrbStack / colima / default）
# 历史上这里写死 `docker context use default`，在非 Docker Desktop 环境会指向不存在的 socket
if [ -n "${DOCKER_CONTEXT:-}" ]; then
    docker context use "${DOCKER_CONTEXT}" >/dev/null 2>&1 || true
fi
BUILDER_NAME="${BUILDER_NAME:-$(docker context show 2>/dev/null || echo default)}"

echo ""
echo "🔨 构建多平台镜像..."
echo ""

# 2026-12-25 最新产物格式：release/ 只保留 tar.gz，Docker 构建上下文在 tmp/ 临时展开。
CTX_DIR=$(mktemp -d "${TMPDIR:-/tmp}/memo-docker-ctx.XXXXXX")
trap 'rm -rf "${CTX_DIR}"' EXIT

# scratch 镜像里没有 CA 证书与时区数据，必须从宿主机带进去：
# 不带证书时任何 HTTPS 出站都报 x509: certificate signed by unknown authority
# （匿名统计上报、检查更新都会失败，2026-12-02 实测）。
CA_SRC="/etc/ssl/cert.pem"
if [ ! -f "$CA_SRC" ]; then
  echo "Error: 找不到宿主机 CA 证书 $CA_SRC" >&2
  exit 1
fi
mkdir -p "${CTX_DIR}/payload/etc/ssl"
cp "$CA_SRC" "${CTX_DIR}/payload/etc/ssl/cert.pem"
mkdir -p "${CTX_DIR}/payload/usr/share/zoneinfo/Asia"
for z in Asia/Shanghai UTC GMT; do
  if [ -f "/usr/share/zoneinfo/$z" ]; then
    mkdir -p "$(dirname "${CTX_DIR}/payload/usr/share/zoneinfo/$z")"
    cp "/usr/share/zoneinfo/$z" "${CTX_DIR}/payload/usr/share/zoneinfo/$z"
  fi
done
mkdir -p "${CTX_DIR}/payload/tmp"
touch "${CTX_DIR}/payload/tmp/.keep"
chmod 1777 "${CTX_DIR}/payload/tmp"

mkdir -p "${CTX_DIR}/linux-amd64" "${CTX_DIR}/linux-arm64"
COPYFILE_DISABLE=1 tar -xzf "${LINUX_TAR_AMD64}" -C "${CTX_DIR}/linux-amd64" --strip-components=1
COPYFILE_DISABLE=1 tar -xzf "${LINUX_TAR_ARM64}" -C "${CTX_DIR}/linux-arm64" --strip-components=1

# 创建 Dockerfile
cat > "${CTX_DIR}/Dockerfile" << EOF
FROM scratch

ARG TARGETARCH
ARG VERSION

COPY linux-\${TARGETARCH}/memo /app/memo
COPY linux-\${TARGETARCH}/www /app/www
COPY payload/etc/ssl/cert.pem /etc/ssl/cert.pem
COPY payload/usr/share/zoneinfo /usr/share/zoneinfo
COPY --chmod=1777 payload/tmp /tmp

VOLUME ["/app/data"]
EXPOSE 8905

ENTRYPOINT ["/app/memo", "-port", "8905", "-data-dir", "/app/data", "-web-dir", "/app/www"]
EOF

# 构建多平台镜像
# 多平台产物导出为 OCI 归档（buildx 的 docker 导出器不支持 manifest list）：
# 归档随发行目录分发，可用 `docker load -i` 导入，也可用 skopeo 直接推送 Docker Hub
OCI_ARCHIVE="${PROJECT_DIR}/${RELEASE_DIR}/${APP_NAME}-v${VERSION}-docker-multiarch.oci.tar"
docker buildx build \
    --builder "${BUILDER_NAME}" \
    --platform linux/amd64,linux/arm64 \
    --build-arg VERSION=${VERSION} \
    -t "${IMAGE_NAME}:v${VERSION}" \
    -t "${IMAGE_NAME}:latest" \
    --output "type=oci,dest=${OCI_ARCHIVE}" \
    "${CTX_DIR}"

# 导入本机镜像，便于本地 `docker run` 验证
docker load -i "${OCI_ARCHIVE}" >/dev/null

# Docker Desktop 图形导入要求归档里有 docker save 的 manifest.json，
# 纯 buildx OCI layout 只有 index.json，会被判「导入文件无效」。
# 用 docker save 重写同一归档（保留多架构 index 与两个 tag）。
DOCKER_SAVE_ARCHIVE="${OCI_ARCHIVE}.docker-save"
docker save --platform linux/amd64,linux/arm64 \
    -o "${DOCKER_SAVE_ARCHIVE}" \
    "${IMAGE_NAME}:v${VERSION}" "${IMAGE_NAME}:latest"
mv "${DOCKER_SAVE_ARCHIVE}" "${OCI_ARCHIVE}"
if tar -tf "${OCI_ARCHIVE}" | grep -qx 'manifest.json'; then
    echo "  📦 镜像已导入本机 Docker，归档已补齐 manifest.json 兼容格式"
else
    echo "  ❌ 归档缺少 manifest.json" >&2
    exit 1
fi

# 生成 docker-compose 文件（每次构建 docker 后自动生成）
# - docker-compose.v<版本>.yml：固定版本，不自动更新
# - docker-compose-latest.yml：跟随 latest，并用 Watchtower 自动更新
COMPOSE_VER="${RELEASE_DIR}/docker-compose.v${VERSION}.yml"
COMPOSE_LATEST="${RELEASE_DIR}/docker-compose-latest.yml"

cat > "${COMPOSE_VER}" << EOF
# 备忘录 Docker Compose 配置（固定版本 v${VERSION}）
# ===========================================================
# 零基础照做：
#   1. 在本文件所在目录执行：docker compose -f docker-compose.v${VERSION}.yml pull
#   2. 启动：docker compose -f docker-compose.v${VERSION}.yml up -d
#   3. 浏览器访问：http://localhost:8905 （首次打开先注册管理员账号）
#   4. 看状态：docker compose -f docker-compose.v${VERSION}.yml ps
#   5. 看日志：docker compose -f docker-compose.v${VERSION}.yml logs -f --tail=100
# 常见问题：
#   - 端口冲突（Address already in use）：把 ports 里冒号左边的 8905 改成别的端口，例如 "18905:8905"。
#   - 拉镜像失败：检查网络/代理，或先 docker load -i techfunway-memo-v${VERSION}-docker-multiarch.oci.tar 导入离线镜像。
#   - 数据都在同级的 data 文件夹：升级时不要删；彻底重装请先 down，再手动删除 data 文件夹（down -v 不会删绑定目录）。
#   - 如果旧版用了命名卷：旧数据仍在命名卷中，不会自动迁移到 ./data；用 docker volume inspect 找到宿主机路径后复制数据，或继续挂载旧卷。
# ===========================================================
services:
  memo:
    # 镜像名称：techfunways/memo 是 Docker Hub 上的镜像仓库名，不要改
    image: ${IMAGE_NAME}:v${VERSION}
    # 容器名：便于 docker ps 里辨认；同一台机器上多个实例时改成不同名字
    container_name: memo
    # 重启策略：容器异常退出或宿主机重启后自动拉起；unless-stopped=手动停止后不再自动启动
    restart: unless-stopped
    # 端口映射：左边是宿主机端口、右边是容器内端口；容器内固定 8905，改了右边会打不开
    ports:
      - "8905:8905"
    # 数据目录：默认把数据放在本文件同级的 data 文件夹（数据库/上传图片/日志）
    # 升级不要删；想放到别的目录，改冒号左边的路径，例如 "/volume1/docker/memo/data:/app/data"
    volumes:
      - ./data:/app/data
EOF

cat > "${COMPOSE_LATEST}" << EOF
# 备忘录 Docker Compose 配置（跟随 latest 自动更新）
# ===========================================================
# 零基础照做：
#   1. 在本文件所在目录执行：docker compose -f docker-compose-latest.yml pull
#   2. 启动：docker compose -f docker-compose-latest.yml up -d
#   3. 浏览器访问：http://localhost:8905 （首次打开先注册管理员账号）
#   4. 看状态：docker compose -f docker-compose-latest.yml ps
#   5. 看日志：docker compose -f docker-compose-latest.yml logs -f --tail=100
# 常见问题：
#   - 端口冲突（Address already in use）：把 ports 里冒号左边的 8905 改成别的端口，例如 "18905:8905"。
#   - 拉镜像失败：检查网络/代理，或改用固定版本 compose 并按说明导入离线镜像。
#   - 数据都在同级的 data 文件夹：升级时不要删；彻底重装请先 down，再手动删除 data 文件夹（down -v 不会删绑定目录）。
#   - Watchtower 默认每小时检查一次带更新标签的镜像并自动升级本服务；不想自动升级可删掉 watchtower 服务。
# ===========================================================
services:
  memo:
    # 镜像名称：techfunways/memo:latest 始终跟随最新发布版；想固定版本请改用 docker-compose.v${VERSION}.yml
    image: ${IMAGE_NAME}:latest
    # 容器名：便于 docker ps 里辨认；同一台机器上多个实例时改成不同名字
    container_name: memo
    # 重启策略：容器异常退出或宿主机重启后自动拉起；unless-stopped=手动停止后不再自动启动
    restart: unless-stopped
    # 端口映射：左边是宿主机端口、右边是容器内端口；容器内固定 8905，改了右边会打不开
    ports:
      - "8905:8905"
    # 数据目录：默认把数据放在本文件同级的 data 文件夹（数据库/上传图片/日志）
    # 升级不要删；想放到别的目录，改冒号左边的路径，例如 "/volume1/docker/memo/data:/app/data"
    volumes:
      - ./data:/app/data
    # 标签：让 Watchtower 识别本服务并自动更新镜像；不使用 Watchtower 可以删掉这行
    labels:
      # 开关值：true 表示允许 Watchtower 自动更新本服务；改成 false 则不再自动更新
      com.centurylinklabs.watchtower.enable: "true"

  # 自动更新服务：定时检查镜像新版本并自动升级 memo 服务；不需要自动更新可整段删除
  watchtower:
    # 镜像名称：Watchtower 官方镜像；一般不用改
    image: containrrr/watchtower:latest
    # 容器名：便于 docker ps 里辨认；与别的 Watchtower 重名时改一下
    container_name: memo-watchtower
    # 重启策略：异常退出或宿主机重启后自动拉起
    restart: unless-stopped
    # 卷挂载：必须挂载 Docker Socket 才能控制容器更新；删掉会导致无法检测/更新
    volumes:
      # Docker 守护进程通信文件：冒号左边是宿主机路径，一般不改；挂载它等价于把 Docker 控制权交给该容器，请只在可信环境使用
      - /var/run/docker.sock:/var/run/docker.sock
    # 启动参数：以下各项按顺序传给 Watchtower
    command:
      # 只更新带 watchtower.enable=true 标签的容器，避免误升级其他服务
      - --label-enable
      # 升级后自动清理旧镜像，节省磁盘空间
      - --cleanup
      # 检查间隔参数名：表示后面跟一个秒数
      - --interval
      # 检查间隔秒数：3600 秒=1 小时；想更频繁可改小，想省资源可改大
      - "3600"
EOF

echo "  📄 docker-compose 已生成: ${COMPOSE_VER}"
echo "  📄 docker-compose 已生成: ${COMPOSE_LATEST}"

# 生成校验和（仅本机留档，按最新口径不上传发行版）
(
  cd "${PROJECT_DIR}/${RELEASE_DIR}"
  find . -maxdepth 1 -type f \( -name "techfunway-memo-*" -o -name "techfunway-memo_*" -o -name "docker-compose*.yml" \) \
    | sed "s#^\./##" | LC_ALL=C sort | xargs shasum -a 256 > SHA256SUMS
)
echo "  🧾 校验和已生成: ${RELEASE_DIR}/SHA256SUMS"

echo ""
echo "✅ 完成!"
echo ""
echo "📦 本地镜像:"
docker images "${IMAGE_NAME}" --format "  {{.Repository}}:{{.Tag}}" | sort -u
echo ""
echo "💡 运行: docker run -p 8905:8905 -v ./data:/app/data ${IMAGE_NAME}:v${VERSION}"
