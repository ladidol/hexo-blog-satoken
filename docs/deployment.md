# 本地部署与数据管理

[English](#english) · [详细配置](../blog-go/README.md) · [返回首页](../README.md)

### 第一次启动

使用 Bash，在 Linux、macOS 或 Windows 的 WSL 2 里运行。Windows 直接使用原生 Go 会缺少 Unix 文件接口。WSL 用户建议在 `~/src` 等 Linux 路径下工作，避免 npm 在跨文件系统上逐个读取依赖。

1. 确认 `go version` 至少为 1.22，`go env CGO_ENABLED` 为 `1`，并且 `cc --version`、`python3 --version`、`node -v`、`npm -v` 可用。Ubuntu 可安装 `build-essential`，macOS 可安装 Xcode Command Line Tools。
2. 进入仓库的 `blog-go` 目录，运行 `bash scripts/preview.sh`。初次启动会从锁文件构建两个 Vue 应用，再编译并启动一个 Go 进程。脚本不会在源目录运行 npm。
3. 访问 [首页](http://localhost:8080) 和 [后台](http://localhost:8081/login)，两个页面都使用 `localhost`。在另一个终端进入 `blog-go`，用 `cat data/initial-admin.txt` 查看空库生成的账号。此文件只记录初始凭据，改密后使用新密码。
4. 预览终端按 Ctrl+C 后等待进程退出。再次启动保留数据，需要重新登录。单独使用旧版后台脚本启动的进程才由 `bash scripts/stop.sh` 管理。

### 选择运行方式

| 场景 | 在 `blog-go` 下执行 |
| --- | --- |
| 首次运行或复用前端 | `bash scripts/preview.sh` |
| 在未改动的源码上重新安装依赖并构建 | `bash scripts/preview.sh --rebuild` |
| 拉取了新的 Vue 代码，或旧副本被编辑过 | `BLOG_PREVIEW_DIR=.local-frontends-v2 bash scripts/preview.sh`，选择一个未使用的目录名并在后续启动时继续使用 |
| 只运行 API | `CGO_ENABLED=1 go run ./cmd/blog` |
| 手工指定已构建目录 | `go run ./cmd/blog -preview .local-frontends`，目录中应有 `blog/dist` 和 `admin/dist` |
| 只预览一个前端 | 启动 API 后执行 `python3 scripts/prepare-frontends.py --serve blog` 或 `--serve admin` |

前端端口固定为 8080 和 8081，`/api` 在进程内转交同一个 Gin 路由。后端默认监听 `127.0.0.1:8888`。数据库和文件使用 `BLOG_DATA_DIR`，默认是当前目录的 `data`。更换端口时同步修改 `BLOG_PUBLIC_URL`。旧文章里的绝对路径不会自动改写。

### 备份与恢复

先停止进程，再在 `blog-go` 运行以下命令。自定义数据目录时相应替换 `data`。备份包含初始账号文件和业务数据，放在仓库之外并限制访问。

```bash
umask 077
archive="$HOME/blog-$(date +%Y%m%d-%H%M%S).tar.gz"
tar -czf "$archive" data
restore=$(mktemp -d)
tar -xzf "$archive" -C "$restore"
BLOG_DATA_DIR="$restore/data" bash scripts/preview.sh
```

在新目录验证文章和图片，再决定是否切换。整个数据目录的备份包括 SQLite 可能留下的 WAL、SHM 文件和本地上传资源。外部对象存储需要独立备份。

### 常见问题

- **端口被占用**　检查是否已运行旧脚本或另一套预览。关闭自己启动的服务后重试，不要按端口强行结束未知进程。
- **副本校验失败**　脚本会保留已有副本。换一个 `BLOG_PREVIEW_DIR` 再启动即可。
- **登录后跳回登录页**　浏览器两端都使用 `localhost`，不要混用 `127.0.0.1`。检查后端是否刚刚重启。
- **静态文件或外部服务不完整**　默认封面和头像随 Go 服务提供。部分图标、字体、公式及第三方登录仍有网络依赖。邮件和云存储配置见 [环境变量表](../blog-go/README.md#配置键)。

### 使用 Java 后端

保留原有 Java 8 / Maven 部署方式。基于 [配置模板](../blog-springboot/src/main/resources/application-online.yml) 在本机创建被忽略的 `application-prod.yml`，填写自己的 MySQL、Redis、RabbitMQ 和所选搜索服务配置。先检查 [初始化脚本](../blog-springboot/src/main/doc/db/init_blog.sql)，只在独立的空库执行。进入 `blog-springboot` 后用 `mvn spring-boot:run -Dspring-boot.run.profiles=prod` 指定配置。前端独立预览时用 `--backend` 指向本机 Java 服务。不要同时让两套服务占用相同端口。本次验证范围是 Go 版。

## English

Run all commands below in `blog-go` on Linux, macOS or WSL 2. Install Go 1.22+, a C compiler (CGO enabled), Bash, Python 3.9+ and Node.js with npm.

- Run `bash scripts/preview.sh`. Open [the blog](http://localhost:8080) and [admin](http://localhost:8081/login). Use `localhost` consistently for cookies. Read the generated credentials from `data/initial-admin.txt`. Stop the foreground process with Ctrl+C.
- Both apps use the same Gin handler for `/api`. For API-only use, run `CGO_ENABLED=1 go run ./cmd/blog`. Check [health](http://localhost:8888/healthz). Set `BLOG_ADDR` and `BLOG_PUBLIC_URL` together if you change the API port.
- To rebuild unchanged sources, use `bash scripts/preview.sh --rebuild`. When sources change or a prepared copy has local edits, select a fresh path with `BLOG_PREVIEW_DIR=.local-frontends-v2 bash scripts/preview.sh` and reuse that variable on subsequent runs.
- Stop the service before backing up all of `data/`, including SQLite sidecar files, uploads and initial credentials. Restore to a new directory and point `BLOG_DATA_DIR` at it. Verify posts and images before switching. Store backups outside the repository.
- For Java, use JDK 8 and Maven. Review the SQL before importing into an empty MySQL database. Copy the online template to a private `application-prod.yml` and configure the backing services. Run `mvn spring-boot:run -Dspring-boot.run.profiles=prod` in `blog-springboot`. Java deployment and live third-party services were not tested in this release.
