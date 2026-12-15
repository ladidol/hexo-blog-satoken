# 更新记录 · Changelog

## v0.2.0 · 本地联合预览

- `blog-go/` 的原创代码采用 [MIT 许可证](blog-go/LICENSE)，其他目录的授权范围不变。

- `bash scripts/preview.sh` 统一启动读者端、管理端和 API。原有独立后端及 Python 预览入口保留。
- `-preview` 让 Go 直接提供两套已构建页面。浏览器可刷新文章或后台路由，缺失的静态资源返回 404。
- 新建站点使用月夜山湖封面、本地简介与站点头像。旧数据库不会在启动时重新初始化。
- 新增中英文说明、截图、部署指南、自动测试和 [验证记录](docs/verification.md)。

**升级**　先停止服务并备份整个数据目录。如果之前准备过旧版前端副本，请用 `BLOG_PREVIEW_DIR=.local-frontends-v2 bash scripts/preview.sh` 创建独立副本。无需修改数据库结构。

**English**　This release adds a single-command local preview for both Vue applications and the Go API, a local cover and introduction for new sites, and repeatable tests. Existing data and API-only startup remain supported. Back up the data directory before upgrading and use a fresh `BLOG_PREVIEW_DIR` if your earlier build was made from different sources.
