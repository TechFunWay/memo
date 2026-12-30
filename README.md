# 备忘录

一款支持多用户、自适应 PC/移动端的备忘录应用，采用 Vue 3 + Go + SQLite 技术栈，单文件部署，开箱即用。

> 📋 **[查看更新日志 → CHANGELOG.md](./CHANGELOG.md)**

## 界面预览

| 登录 | 文件夹管理 | 账号与安全 |
|---|---|---|
| ![登录](docs/screenshots/memo-login.png) | ![文件夹管理](docs/screenshots/memo-folder.png) | ![账号与安全](docs/screenshots/memo-security.png) |

## ✨ 特性

- 🎨 **晴岚工作台**: 全幅侧栏、统一顶栏与主推卡片网格，默认晴岚蓝白配色；侧栏可切换暖纸配色，浅色与深色外观都耐看
- 📱 **响应式设计**: 自动适配手机、平板与 PC，侧栏在小屏自动收进抽屉
- 🪟 **飞牛双入口**: 局域网直连与统一网关同时可用，直连走应用账号、网关走飞牛身份，数据互通
- ✍️ **富文本编辑**: 加粗/斜体/下划线/删除线、文字颜色与高亮、有序无序列表、标题、清除格式
- 📌 **置顶与收藏**: 重要备忘录一键置顶、收藏，置顶项排在最前
- 🔐 **多用户支持**: 完整的用户认证与权限管理，管理员后台可增删改用户
- 🔑 **三重安全问题找回密码**: 设置三个安全问题，忘记密码答全后自助重置
- 📷 **图片上传**: 支持剪贴板粘贴和拖拽上传
- 📂 **文件夹管理**: 树形文件夹分类
- 🔍 **搜索与分页**: 按标题/正文快速查找，列表自动分页
- 🕐 **时间记录**: 同时显示创建时间与更新时间（北京时间）
- ⚙️ **系统配置**: 管理员可控制注册开关等配置
- 🚀 **一键部署**: 单文件部署，支持二进制、Docker、飞牛 NAS 三种方式

## 安装与使用（零基础照着做）

### 0. 先搞懂一件事：它是网页服务

**它不是一个双击就弹窗的桌面软件，装了也不会在桌面出现图标。** 程序启动后，会在你的电脑上开一个「网站」，你用**浏览器**访问就能用。

- 启动时弹出的那个**黑色命令行窗口，就是服务本身**，用的时候**千万别关它**——一关窗口，网站就停了。
- 双击 `memo.exe` 之所以看起来「没反应」，是因为它是**后台服务**、不带界面。请用下面 Windows 一节的 `start.bat`，或手动在命令行里启动。
- 第一次打开要**注册**，第一个注册的账号自动成为**管理员**。
- 程序启动时会自动在 `www`、`ui`、`static/dist` 里寻找前端页面；为了让启动位置更明确，下面命令都显式带了 `-web-dir ./www`。如果解压后提示找不到前端或打开 404，请确认 `www` 文件夹和程序在同一级目录。

### 1. 选一种安装方式

| 你的情况 | 用哪个方式 | 一句话理由 |
|---|---|---|
| 有一台飞牛 NAS | 飞牛 fnOS | 点几下装好，开机自启，手机随时访问 |
| 有 Docker（群晖/威联通/服务器/自己电脑） | Docker | 一条命令，升级方便，数据不丢 |
| Windows 电脑，不想装任何东西 | Windows | 解压即用 |
| Mac 电脑 | macOS | 解压即用 |
| Linux 服务器 | Linux | 解压即用，可配开机自启 |

下载渠道（五种方式都用这里的包）：

| 渠道 | 地址 |
|---|---|
| GitHub Releases（推荐） | <https://github.com/TechFunWay/memo/releases> —— 各平台压缩包、飞牛 `.fpk`、`docker-compose` 与 Docker 镜像归档 |
| Gitee 发行版 | <https://gitee.com/TechFunWay/memo/releases> —— 国内镜像，版本说明与 GitHub 同步，下载链接指向 GitHub 附件 |
| Docker 镜像 | `docker pull techfunways/memo:latest`（amd64 / arm64 多平台） |
| 官网介绍页 | <https://techfunway.wycto.cn/fnapp/memo> |

**文件名怎么读**：`techfunway-memo-v1.4.0-linux-amd64.tar.gz`

- 系统取值是 `linux` / `macos` / `windows`（注意 macOS 这里是 `macos`，不是 `darwin`）
- 文件名带 `v` 版本号（例如 `v1.4.0`）；Docker 标签也写作 `v1.4.0`
- `amd64` = Intel/AMD 的 64 位；`arm64` = ARM 64 位（Apple 芯片、部分 NAS）
- **Windows 用 `.zip`，Linux / macOS 用 `.tar.gz`**；Windows 可直接右键解压，老系统可装 7-Zip。
- `.fpk` 是飞牛安装包（如 `techfunway-memo_v1.4.0_x86.fpk`）；`docker-multiarch.oci.tar` 是离线导入 Docker 镜像用的归档；`docker-compose.v1.4.0.yml` / `docker-compose-latest.yml` 是 Docker Compose 配置。

### 2. 方式一：Windows

1. **下载** `techfunway-memo-v1.4.0-windows-amd64.zip`。
2. **解压**：右键压缩包 →「全部解压缩」（或 7-Zip）→ 解压到当前文件夹。**不要在压缩包里直接双击运行。**
   解压后目录里应该有：`memo.exe`、`www\`（前端，**不能少**）、`start.bat`、几个 `README-*.md`、`usage.html`。
3. **推荐做法：双击 `start.bat`**。它会切到当前目录并启动服务，数据存到同目录 `data`，前端用同目录 `www`。想加自己的参数，可在命令行运行 `start.bat -port 18905`。
4. **或者手动启动**：在解压目录地址栏输入 `cmd` 回车，输入 `memo.exe -data-dir .\data -web-dir .\www` 回车。
5. **成功的样子**：窗口里会打印服务名、数据目录、前端目录和访问地址（`http://localhost:8905`），就说明启动成功了。
6. **打开使用**：浏览器地址栏输入 <http://localhost:8905>，先点「注册」建管理员账号。
7. **关闭服务**：在那个黑窗口按 `Ctrl + C`，或直接关掉窗口。

### 3. 方式二：macOS

1. **先看芯片**：苹果菜单 → 关于本机 →「芯片」一栏。`Apple M1 / M2 / M3 / M4` 下载 `macos-arm64`；`Intel` 下载 `macos-amd64`。
2. **解压**：双击 `.tar.gz` 即自动解压出同名文件夹。
3. **第一次运行会被系统拦住**（程序未签名，属正常现象）：右键点 `memo` 文件 → 打开 → 再点「打开」；或在终端执行一次 `xattr -d com.apple.quarantine ./memo`。
4. **启动**：打开「终端」，`cd` 到解压出来的目录，执行（注意必须带 `-web-dir ./www`）：

   ```bash
   ./memo -data-dir ./data -web-dir ./www
   ```

   > 也可以直接用自带的启动脚本并把参数传进去：`./start.sh -web-dir ./www`。偷懒写法：在访达里把文件夹拖进终端窗口，会自动填好路径。
5. **打开使用**：浏览器访问 <http://localhost:8905>。

### 4. 方式三：Linux

1. **看架构**：`uname -m` —— `x86_64` 用 `linux-amd64`，`aarch64` 用 `linux-arm64`。
2. **解压并赋权**：

   ```bash
   tar -xzf techfunway-memo-v1.4.0-linux-amd64.tar.gz
   cd techfunway-memo-v1.4.0-linux-amd64
   chmod +x memo      # 不写这步会报 Permission denied
   ```

3. **前台试跑**：`./memo -data-dir ./data -web-dir ./www`，浏览器能打开就说明没问题，`Ctrl + C` 停掉。
4. **后台常驻（systemd）**：新建 `/etc/systemd/system/memo.service`：

   ```ini
   [Unit]
   Description=Memo 备忘录
   After=network.target
   
   [Service]
   Type=simple
   WorkingDirectory=/opt/memo
   ExecStart=/opt/memo/memo -data-dir /opt/memo/data -web-dir /opt/memo/www
   Restart=always
   RestartSec=5
   User=memo
   
   [Install]
   WantedBy=multi-user.target
   ```

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable --now memo
   sudo systemctl status memo      # 看是否 active (running)
   ```
5. **放行端口**：`sudo ufw allow 8905/tcp`（Debian/Ubuntu）或 `sudo firewall-cmd --add-port=8905/tcp --permanent && sudo firewall-cmd --reload`（CentOS/RHEL）。

### 5. 方式四：Docker（推荐 NAS / 服务器）

1. **先装 Docker**：Windows / macOS 装 [Docker Desktop](https://www.docker.com/products/docker-desktop/)，Linux 用 `curl -fsSL https://get.docker.com | sh`。装完等托盘图标变绿，或 `docker info` 能正常输出再继续。
2. **推荐用 compose**：新建一个目录，放入 `docker-compose.yml`：

   ```yaml
   services:
     memo:
       image: techfunways/memo:v1.4.0   # 想固定版本写 v1.4.0，自动跟随最新版写 latest
       container_name: memo
       restart: unless-stopped
       ports:
         - "8905:8905"                 # 左边是电脑上的端口，右边是容器内端口，别改右边
       volumes:
         - ./data:/app/data            # 数据目录，映射到当前目录下的 data/
   ```

   > 发行版附件里的 `docker-compose.v1.4.0.yml`（固定版本）和 `docker-compose-latest.yml`（自动更新）已写好完整中文注释，可直接下载使用；把文件放到空目录后执行 `docker compose -f 文件名 up -d` 即可。

   > 镜像内部已经写死了 `-web-dir /app/www`，所以 Docker 方式**不用你再管前端目录**。

   ```bash
   docker compose up -d        # 启动
   docker compose logs -f      # 看日志，Ctrl+C 退出查看（不会停服务）
   docker compose down         # 停止（数据在 ./data 里，不会丢）
   docker compose pull && docker compose up -d   # 升级
   ```

3. **或者一条命令**：

   ```bash
   docker run -d --name memo \
     -p 8905:8905 \
     -v /你的路径/memo-data:/app/data \
     --restart unless-stopped \
     techfunways/memo:latest
   ```

4. **端口被占用**：改冒号**左边**的数字，例如 `-p 18905:8905`，然后访问 `http://localhost:18905`。改右边（容器内端口）会导致打不开，这是最常见的错误。
5. **数据在哪**：compose 用相对路径 `./data` 就是当前目录下的 `data/`；用命名卷的话，`docker volume inspect <卷名>` 能看到宿主机实际路径。**删容器不丢数据，删卷才丢。**

### 6. 方式五：飞牛 fnOS（应用中心安装包）

1. **看 CPU 架构**：飞牛「系统设置 → 关于」里看处理器。Intel / AMD 选 `x86`，ARM 选 `arm64`。
2. **下载** `techfunway-memo_v1.4.0_x86.fpk` 或 `techfunway-memo_v1.4.0_arm64.fpk`（版本号按实际版本替换）。
   文件名里的 `x86` 对应 Intel/AMD 机器，`arm64` 对应 ARM 机器。
3. **安装**：飞牛桌面 → 应用中心 → 右上角「手动安装」→ 选择下载的 `.fpk` → 等待完成。
4. **打开**：装好后桌面出现「备忘录」图标，点开即用。走飞牛统一网关，**不用记端口、不用自己输地址**，前端目录也由安装包自动配好。
5. **登录**：可以点「使用飞牛 NAS 登录」，也可以普通账号密码注册登录。
6. **数据位置**：存在飞牛的应用数据目录里，**卸载应用不会删数据**，重装 / 升级都不丢。

### 7. 启动参数逐项说明

用 `memo.exe -h`（macOS / Linux 用 `./memo -h`）可以随时看到参数列表。

| 参数 | 默认值 | 是干什么的 | 什么时候需要改 |
|---|---|---|---|
| `-port` | `8905` | 服务监听哪个端口，就是浏览器地址里 `:` 后面那个数字 | 端口被别的软件占用时改，例如 `-port 18905`，然后访问 `http://localhost:18905` |
| `-host` | 空（自动） | 直连端口监听地址。留空只绑本机 `127.0.0.1` 和本机各网卡的局域网 IPv4，**不监听 IPv6 全地址**（飞牛上架要求） | 一般不用改。只允许本机填 `127.0.0.1`；确实需要公网可达（全部 IPv4+IPv6，有暴露风险）填 `0.0.0.0`；飞牛包在「运行配置 → 监听地址」填 |
| `-data-dir` | `./data` | **所有数据都放这个文件夹**：数据库、上传的图片、日志 | 想把数据放到别的盘（如 NAS 存储空间、D 盘）时改 |
| `-web-dir` | `./static` | 前端页面文件所在目录 | ⚠️ **手动命令行启动时必改**：发行包前端在 `www`，要写 `-web-dir ./www`，否则浏览器 404。Docker / 飞牛包内部已自动配好 |
| `-reset-admin` | 关 | 重置管理员密码的开关（配合 `-admin-pass` 指定新密码） | 忘记管理员密码时用 |
| `-admin-pass` | 空 | 配合 `-reset-admin` 指定重置成的新密码 | 重置密码时用，**用完请尽快改掉** |
| `-fnos-app` | 关 | 以飞牛统一网关模式运行（走 Unix Socket） | **只在飞牛上由安装包自动加**，手动部署不要用 |
| `-gateway-socket` | 空 | 飞牛网关 Socket 路径（配合 `-fnos-app`） | 同上，飞牛安装包自动填 |
| `-gateway-prefix` | `/app/techfunway-memo` | 飞牛网关路径前缀（配合 `-fnos-app`） | 一般不改 |
| `-h` | — | 打印全部参数说明后退出 | 忘了参数怎么写 |

**环境变量对照表**：环境变量优先级**高于**命令行参数。memo 主要还是靠命令行参数，Docker / 飞牛镜像内部已经帮你传好了。

| 环境变量 | 对应参数 | 说明 |
|---|---|---|
| `WEB_DIR` | `-web-dir` | 前端目录，设了就不用再传 `-web-dir` |
| `ADMIN_PASS` | `-admin-pass` | 配合 `-reset-admin` 重置密码时用 |
| `STATS_ENDPOINT` | 无 | 统计上报地址，仅测试时改 |

**常用组合示例**（每条都写明做了什么）：

```bat
:: Windows：换成 18905 端口，数据放 D 盘（避开系统盘）
memo.exe -port 18905 -data-dir D:\memo-data -web-dir .\www
```

```bash
# macOS / Linux：换端口 + 数据放指定目录（一定带 -web-dir ./www）
./memo -port 18905 -data-dir /mnt/disk/memo -web-dir ./www

# 忘记管理员密码：重置为 abc12345 后退出
./memo -reset-admin -admin-pass abc12345 -data-dir ./data
```

### 8. 数据存在哪、怎么备份、怎么升级

数据全部在 `-data-dir` 指定的目录里（默认 `./data`）：

```
data/
├── db/database.db      ← 数据库（账号、备忘录、文件夹全在这）
├── upload/             ← 上传的图片（按日期分文件夹）
└── logs/               ← 运行日志
```

- **备份**：停服务后把整个 `data` 目录复制走即可；也可以在应用内「系统管理 → 备份」生成并下载 `.db` 文件。
- **恢复**：应用内「备份 → 恢复」支持从**本地上传**一个 `.db` 备份文件恢复，恢复前会自动做一次安全快照，失败不会改动现有数据。换电脑迁移就用这个。
- **升级**：替换掉 `memo` 程序与 `www` 前端目录（或 `docker compose pull && docker compose up -d`），**`data` 目录一个字都不要动**，重启后自动迁移数据库结构，数据不会丢。

### 9. 常见问题

**① 双击 `memo.exe` 没反应 / 窗口一闪就没了**
→ 它是后台服务，不是桌面软件。用 `start.bat` 启动；想看报错就在该目录开命令行运行 `memo.exe`，窗口会停住并打印错误。

**② 浏览器打开显示 `404 page not found`（最常见！）**
→ 先确认 `www` 文件夹和 `memo` 程序在同一级目录（不能只复制走 `memo` 一个文件）。程序会自动寻找 `www`，若目录被改名，请把目录改回 `www`，或在启动命令末尾显式加上 `-web-dir ./www`（macOS / Linux）或 `-web-dir .\www`（Windows）。

**③ 提示端口被占用（`address already in use`）**
→ 8905 被别的程序占了。换一个端口：`memo.exe -port 18905 -data-dir .\data -web-dir .\www`，然后访问 `http://localhost:18905`。

**④ 忘记管理员密码**
→ 执行 `memo.exe -reset-admin -admin-pass 你的新密码 -data-dir .\data`，密码会被重置成你指定的新密码，登录后请立刻改掉。

**⑤ 手机怎么访问**
→ 手机和电脑连**同一个 WiFi**，在手机浏览器打开 `http://<电脑的局域网IP>:8905`，例如 `http://192.168.1.10:8905`。查本机 IP：Windows 命令行输入 `ipconfig` 找「IPv4 地址」；macOS / Linux 用 `ifconfig` 或 `ip addr`。

**⑥ Windows 防火墙拦住 / 手机打不开**
→ 第一次启动如果弹出「是否允许访问网络」，一定要点**允许**。已拒绝的话，去「Windows 安全中心 → 防火墙和网络保护 → 允许应用通过防火墙」把 `memo.exe` 勾上（专用网络即可）。

**⑦ 升级会不会丢数据**
→ 不会，只要不动 `data` 目录。升级只替换程序与 `www` 前端文件。


## 🧪 本地模拟正式环境

使用 `make dev` 会编译前端和当前系统平台的后端二进制，并按正式发布包结构组装到项目根目录的 `dev/`：

```bash
make dev

# 使用自定义端口
make dev PORT=8080
```

目录结构：

```text
dev/
├── memo             # 编译后的后端程序
├── start.sh         # 独立启动脚本
├── www/             # 前端构建产物
└── data/            # 数据库、上传文件和日志
```

构建完成后服务以前台方式运行，默认访问地址为 `http://localhost:8905`，按 `Ctrl+C` 停止。

重复执行 `make dev` 时：

1. 重新编译前端与后端；
2. 替换 `dev/memo` 和 `dev/www/`；
3. 保留 `dev/data/` 中的运行数据；
4. 检测目标端口，先尝试正常停止占用进程，未及时退出时再强制停止；
5. 从 `dev/` 目录启动新程序。

也可以在完成一次构建后直接运行：

```bash
./dev/start.sh
```

---

## 📖 API 参考

### 认证

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| POST | `/api/auth/register` | 用户注册 | 否 |
| POST | `/api/auth/login` | 用户登录 | 否 |
| GET | `/api/auth/check` | 检查认证状态 | 否 |
| GET | `/api/auth/has-users` | 检查是否有用户 | 否 |
| GET | `/api/auth/security-question` | 获取安全问题 | 否 |
| POST | `/api/auth/verify-security` | 验证答案并重置密码 | 否 |
| GET | `/api/auth/me` | 获取当前用户 | 是 |
| PUT | `/api/auth/password` | 修改密码 | 是 |
| PUT | `/api/auth/security-question` | 设置安全问题 | 是 |
| GET | `/api/auth/security-question/check` | 检查是否已设置安全问题 | 是 |

### 备忘录

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/memos` | 获取备忘录列表 | 是 |
| POST | `/api/memos` | 创建备忘录 | 是 |
| GET | `/api/memos/:id` | 获取详情 | 是 |
| PUT | `/api/memos/:id` | 更新备忘录 | 是 |
| DELETE | `/api/memos/:id` | 删除备忘录 | 是 |

### 文件夹

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/folders` | 获取文件夹列表 | 是 |
| POST | `/api/folders` | 创建文件夹 | 是 |
| PUT | `/api/folders/:id` | 更新文件夹 | 是 |
| DELETE | `/api/folders/:id` | 删除文件夹 | 是 |

### 用户管理（仅管理员）

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/users` | 用户列表 | 管理员 |
| POST | `/api/users` | 新增用户（仅普通用户） | 管理员 |
| PUT | `/api/users/:id` | 编辑用户 | 管理员 |
| DELETE | `/api/users/:id` | 删除用户 | 管理员 |
| POST | `/api/users/:id/toggle` | 启用/禁用 | 管理员 |
| POST | `/api/users/:id/reset-password` | 重置密码 | 管理员 |

### 其他

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/version` | 版本信息 | 否 |
| POST | `/api/upload/image` | 上传图片 | 是 |
| GET | `/api/config/public` | 公开配置 | 否 |

---

## 💡 注意事项

1. **第一个注册的用户自动成为管理员**，系统仅允许一个管理员，后台新增的用户均为普通用户
2. **安全问题为三个**，需全部正确回答才能重置密码，建议尽早设置
3. 上传文件保存在 `data/upload/`，按日期分目录
4. 数据库文件为 `data/db/database.db`，升级时自动迁移
5. 日志文件在 `data/logs/memo.log`
6. 密码使用双重 MD5 加密传输和存储
7. 备忘录时间统一按北京时间（东八区）记录与显示

---

## 🛠️ 技术栈

**前端**: Vue 3 + TypeScript / Vite 5 / Naive UI / Tailwind CSS / Pinia / Vue Router

**后端**: Go 1.21+ / Gin Framework / SQLite (modernc.org/sqlite) / Zap

---

## 📄 许可证

本项目基于 [GNU Affero General Public License v3.0](LICENSE)(AGPL-3.0)开源。

这意味着:你可以自由使用、修改和分发本项目,但**任何修改后的版本——包括通过网络以服务形式(如自托管 SaaS)对外提供时——都必须以相同的 AGPL-3.0 协议开源你的完整源代码**。

Copyright © 2026 techfunway

## 支持作者

如果备忘录帮到了你，欢迎微信扫码请作者喝杯咖啡——金额随意，1 元也是心意：

<p align="center">
  <img src="docs/donate-wechat.png" alt="微信收款码" width="240" />
</p>

应用内的赞赏入口统一放在首页侧栏左下角的「支持作者」按钮（手机端在抽屉菜单左下角），不再显示横幅或悬浮按钮；点击「已支持」后会永久记住，升级版本也不会再自动弹出；暂不支持或关闭只影响当前版本。支持完全自愿，不支付不影响任何功能。
