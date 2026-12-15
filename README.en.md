# Hexo Blog · Sa-Token

[简体中文](README.md) · [Deployment](docs/deployment.md#english) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

Write Markdown posts, manage comments and upload images from a Vue dashboard. Use **Go + SQLite** for a self-contained local blog or keep the **Spring Boot + Sa-Token** backend for an existing MySQL installation. Both use the same reader and admin applications.

![Reader homepage with the local landscape cover](docs/screenshots/reader.png)

## Try it in one terminal

Use Linux or macOS with Go 1.22+, a C compiler, Bash, Python 3.9+ and Node.js with npm. On Windows, clone and run the project in your WSL 2 home directory. The first build needs internet access.

```bash
git clone https://github.com/ladidol/hexo-blog-satoken.git
cd hexo-blog-satoken/blog-go
bash scripts/preview.sh
```

The script builds both Vue apps in separate copies. Once the URLs appear, open the [reader](http://localhost:8080) and [dashboard](http://localhost:8081). Subsequent runs reuse the builds. **Ctrl+C** stops all three listeners.

On the first start with an empty database, the backend generates a random administrator password. In a second terminal in `blog-go`, run `cat data/initial-admin.txt`. Keep this file private.

| Try it | Local address |
| --- | --- |
| Open a post and refresh its direct URL | [localhost:8080/articles/1](http://localhost:8080/articles/1) |
| Sign in, edit a post under 文章管理 and refresh the reader | [localhost:8081/login](http://localhost:8081/login) |
| Check the server and SQLite connection | [localhost:8888/healthz](http://localhost:8888/healthz) |

| Article and table of contents | Admin dashboard |
| --- | --- |
| [![Article](docs/screenshots/article.png)](docs/screenshots/article.png) | [![Dashboard](docs/screenshots/admin.png)](docs/screenshots/admin.png) |

## Choose a backend

- **[Go](blog-go/)** uses Gin, SQLite, local files and WebSockets. It creates its own database and does not import MySQL data. [Configuration and backups](docs/deployment.md#english).
- **[Java](blog-springboot/)** uses Spring Boot, MyBatis-Plus, MySQL, Redis and RabbitMQ. Start with the [schema](blog-springboot/src/main/doc/db/init_blog.sql) and [configuration template](blog-springboot/src/main/resources/application-online.yml).

The [reader](blog-vue/blog/) and [dashboard](blog-vue/admin/) use Chinese UI labels. Some fonts, icons and optional SDKs still load from external hosts. The preview is for local use. Mail delivery, cloud storage and social sign-in need separate configuration.

## Checks

Run these in `blog-go`. For the preview check, build both apps first and free ports 8080, 8081 and 8888.

```bash
bash scripts/verify.sh
python3 scripts/check-preview.py
```

[CI workflow](.github/workflows/verify.yml) · [Report a problem](https://github.com/ladidol/hexo-blog-satoken/issues/new) · [Licensing](docs/licensing.md)

The Go backend is available under the [MIT License](blog-go/LICENSE). The interface draws inspiration from Hexo Butterfly, Element Admin and Valine.
