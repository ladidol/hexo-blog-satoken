# 联合预览验证记录

2026-12-15 · Ubuntu 24.04 / WSL 2 x86-64 · Go 1.22.2 / CGO · Node.js 18.19.1 和 22.22.1 · Windows Chrome

## 从空数据目录到成功登录

1. 用 `python3 scripts/prepare-frontends.py --build` 构建两端。读者端及管理端均生成 `dist/index.html`。旧版依赖有弃用、锁文件和构建警告。
2. 通过 `bash scripts/preview.sh` 在隔离目录启动。访问 [读者首页](screenshots/reader.png)，确认新建站点显示本地封面、简介与头像。浏览器测试限制了外部脚本和第三方 API 请求，保留本地服务及部分样式和字体请求。
3. 直接打开 `/articles/1`，确认标题、正文、目录和缩略图正常显示。[文章页截图](screenshots/article.png)
4. 使用该次首次启动生成的账号登录，确认 [管理端首页](screenshots/admin.png) 加载统计数据。退出服务后重新启动临时实例，三个端口可再次绑定。

## 可复现检查

从 `blog-go` 运行。检查脚本使用临时数据，不读个人站点的账号。

| 检查 | 结果 |
| --- | --- |
| `go test -count=1 -json ./...` | 162 个顶层测试通过，无失败或跳过，子测试未重复计数 |
| `bash scripts/verify.sh` | 普通测试和 race 测试各 16 个包通过，`go vet` 和服务构建通过 |
| `go test -v -count=1 ./internal/app` | 两端静态路由、API 根路径、转义、Cookie、缺失资源、占用端口清理通过 |
| `python3 scripts/check-preview.py` | 三个端口、深链接、缺失 JS 返回 404、进程优雅停止通过 |

此次检查只覆盖本地 Go 模式。没有向真实 SMTP、OAuth、OSS 发送测试数据，未在本轮部署 Java 版。早期独立进程的验证见 [2026-09-12 记录](../blog-go/docs/local-verification.md)。
