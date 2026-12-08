# Q

轻量事物追踪与团队协作工具。面向单个小团队：扫码、拍照、记录事实、查找事物、衔接工作。不是 ERP、工作流或复杂管理后台。

## 从这里开始

| 文件 | 用途 |
|---|---|
| [AGENTS.md](AGENTS.md) | 编码 Agent 的开发约束与工作方式 |
| [docs/design.md](docs/design.md) | V1.3 完整设计规格、技术决策与验收清单（需求唯一依据） |
| [docs/prototype/q-prototype-v8.html](docs/prototype/q-prototype-v8.html) | V8 单文件交互原型，仅交互参考 |

设计文档优先于原型。原型中的模拟登录、模拟识别和 LocalStorage 业务存储都不是正式实现。

## 当前状态

已实现阶段 1-3 的核心闭环：

- Go + SQLite（modernc，WAL、外键、FULL）持久化，内嵌 SQL 迁移，单二进制交付。
- 本地账号 + Argon2id + Cookie 会话；所有登录成员权限一致；未登录不能访问业务 API 和原图。
- 对象/记录/图片/关联/搜索：一条记录关联多对象不复制，中文子串搜索，原图按字节保存。
- 标签只是 `T` 开头的编号：生成、二维码打印、绑定唯一性由数据库保证。
- 统一记录编辑器：记录类型、拍照/相册、KV 行内编辑、背景色与对比度、模板（常用/最近）、草稿。
- 分类、共享模板、待办、完成/交接、关注、结束事项。
- 照片条码识别：zxing-wasm 本地 WASM，一图多码，坐标归一化保存到图片区域。
- IndexedDB 多草稿，按账号隔离，保存失败保留、可恢复。

尚未实现（后续阶段）：

- 实时摄像头扫码（当前为拍照/选图识别，需要 HTTPS 后才能加 `getUserMedia`）。
- 浏览器 OCR（PaddleOCR.js）与真机兼容性记录。
- PWA Manifest / Service Worker、安装与离线壳。
- 消息、提醒、轮询、推送、离线业务同步、角色权限、审计系统。

## 本地启动

需要 Go 1.27.4（`go.mod` 锁定语言版本）、Node.js 22.12+、npm。

首次安装依赖：

```sh
cd web && npm install && cd ..
```

生成演示数据（四账号 + 六环节示例）：

```sh
go run . seed-demo
```

演示账号（密码相同，仅用于本地/演示环境）：

```text
liumin 刘敏（销售）
wangming 王明（仓库）
zhanggong 张工（技术）
chenxiao 陈晓（发货）
密码：q-demo-2026
```

只运行后端：

```sh
go run .
# 打开 http://127.0.0.1:8080
```

前端开发（热更新）：

```sh
# 终端 1
go run .
# 终端 2
cd web && npm run dev
# 打开 Vite 提示的地址，/api 会被代理到 Go
```

构建单二进制：

```sh
make build
./bin/q
```

数据默认在 `./data/`：

```text
data/
  q.db
  files/   # 原始图片，不压缩、不转码
```

用 `-data` 指定其他目录。账号维护：

```sh
./bin/q user add liumin --name 刘敏 --role 销售
./bin/q user passwd liumin
./bin/q user disable liumin
./bin/q user list
```

密码至少 8 个字符；交互输入时不会回显，也可以用 `--password` 供脚本使用。

## 检查与构建

```sh
make test        # Go 测试（真实临时 SQLite）
make check       # go vet + Go 测试 + Vue/TS 类型检查
make build       # 构建前端并生成 bin/q
```

前端可用 `cd web && npm run typecheck` 单独检查。

浏览器端到端测试（首次会下载 Chromium）：

```sh
cd web && npx playwright test
```

测试会用临时数据目录启动一个真实 Go 服务，覆盖登录、新建事项、带图片追加记录和未登录跳转。

## 手机与 HTTPS

手机相机、扫码和后续 PWA 需要安全上下文。服务端支持直接提供 TLS：

```sh
# 用 mkcert 生成本地证书（把 HOST 换成这台机器的局域网地址）
make cert HOST=192.168.1.10
go run . -addr 0.0.0.0:8443 -tls-cert data/dev-cert.pem -tls-key data/dev-key.pem
```

手机需要信任 mkcert 的根证书（iOS 还要在“关于本机 → 证书信任设置”中启用）。然后访问 `https://<HOST>:8443`。

如果 TLS 由反向代理终止，启动时加 `-secure-cookie`，让会话 Cookie 标记为 Secure。

## 备份与恢复

首期采用停服务后整目录备份：

1. 停止 Q 进程。
2. 复制整个 `data/` 目录（包含 `q.db`、可能存在的 `q.db-wal`/`q.db-shm` 和 `files/`）。
3. 恢复时把目录放回原位并重新启动。

不要只复制 `q.db` 主文件：运行中的 WAL 数据库那样不是完整备份。数据库和图片必须一起恢复。

## 部署注意

- 正式使用需要设备信任的 HTTPS；不要把无 TLS 的内网 HTTP 地址当作正式手机入口。
- 演示账号密码是公开的，只能用于本地演示，部署前请删除演示数据并重建账号。
- 所有业务数据在服务端 SQLite 和本地图片目录，不依赖外部数据库、消息队列或 OCR 服务。
