# Hexo Blog · Sa-Token

[English](README.en.md) · [运行与备份](docs/deployment.md) · [Go 配置](blog-go/README.md) · [参与开发](CONTRIBUTING.md) · [更新记录](CHANGELOG.md)

一套 Vue 读者端和管理端，两种后端可选。用 **Go + SQLite** 可以在本机写 Markdown、上传图片、管理评论，所有内容保存在一个数据目录里。维护原有 MySQL 站点时，可以继续使用 **Spring Boot + Sa-Token**。

![新建 Go 博客的读者端首页，显示本地山湖封面](docs/screenshots/reader.png)

## 在一个终端里试用

准备 Go 1.22+、C 编译器、Bash、Python 3.9+ 和 Node.js / npm。推荐 Linux 或 macOS，Windows 请在 WSL 2 的 Linux 主目录内克隆和运行。首次构建需要联网。

```bash
git clone https://github.com/ladidol/hexo-blog-satoken.git
cd hexo-blog-satoken/blog-go
bash scripts/preview.sh
```

脚本在独立副本中构建两个前端。看到两个网址后，打开 [读者端](http://localhost:8080) 和 [管理端](http://localhost:8081)。以后再次运行会复用构建结果。在这个终端按 **Ctrl+C** 可同时停止三个服务。

首次创建空库时会生成本地管理员。另开终端，在 `blog-go` 目录运行 `cat data/initial-admin.txt` 查看随机密码。请勿将此文件上传或截图分享。

| 试一试 | 本地入口 |
| --- | --- |
| 阅读第一篇文章，刷新页面验证直达链接 | [localhost:8080/articles/1](http://localhost:8080/articles/1) |
| 登录后，在「文章管理」里编辑文章，再回到读者端刷新 | [localhost:8081/login](http://localhost:8081/login) |
| 检查服务和 SQLite 是否就绪 | [localhost:8888/healthz](http://localhost:8888/healthz) |

| Markdown 阅读与目录 | 后台访问统计 |
| --- | --- |
| [![文章正文、目录和分类](docs/screenshots/article.png)](docs/screenshots/article.png) | [![管理端仪表盘](docs/screenshots/admin.png)](docs/screenshots/admin.png) |

## 选择后端

| | [Go 版](blog-go/README.md) | [Java 版](blog-springboot/) |
| --- | --- | --- |
| 适合 | 本地试用、单机博客、接口开发 | 维护原有 Java 服务、研究分布式组件 |
| 服务 | Gin、SQLite、本地文件、WebSocket | Spring Boot、MyBatis-Plus、MySQL、Redis、RabbitMQ |
| 起点 | [预览、配置与备份](docs/deployment.md) | [数据库脚本](blog-springboot/src/main/doc/db/init_blog.sql) · [Java 实现笔记](项目接口实现细节.md) |

两套后端共用 [读者端](blog-vue/blog/) 和 [管理端](blog-vue/admin/)。Go 版本独立建库，不会导入 MySQL。默认预览使用本机回环地址，外部邮件、社交登录和云存储需要额外配置。前端部分字体、图标和第三方 SDK 仍来自外网。

## 开发与验证

在 `blog-go` 目录执行。第二条命令需要已构建两端并释放 8080、8081、8888 端口。

```bash
bash scripts/verify.sh
python3 scripts/check-preview.py
```

[自动化检查](.github/workflows/verify.yml) 覆盖 Go 测试、数据竞态、静态检查、构建和前端联调。遇到问题请附系统、版本、复现步骤及脱敏后的报错。[提交问题](https://github.com/ladidol/hexo-blog-satoken/issues/new)

Go 后端采用 [MIT 许可证](blog-go/LICENSE)。界面参考 Hexo Butterfly、Element Admin 和 Valine。其他代码与资源的授权范围见 [授权说明](docs/licensing.md)。
