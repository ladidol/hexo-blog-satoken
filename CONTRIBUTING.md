# 参与开发 · Contributing

## 报告问题

请在 [Issues](https://github.com/ladidol/hexo-blog-satoken/issues) 先搜索相同问题，再提供使用的后端、系统、版本、最短复现步骤、预期和实际结果。请移除密码、Cookie、私人地址、生产配置和业务数据。

## 提交改动

每个 PR 聚焦一个可独立检查的行为。修复问题时先用失败的测试复现，再说明修复前后的差异。界面变更请附脱敏的截图。前端源码维护在 `blog-vue`，不要编辑自动生成的副本。

从 `blog-go` 运行下面的检查。请先停止已启动的预览进程。需要重新准备前端副本时参考 [部署文档](docs/deployment.md)。

```bash
bash scripts/verify.sh
python3 scripts/prepare-frontends.py --build
python3 scripts/check-preview.py
```

## English

Search [existing issues](https://github.com/ladidol/hexo-blog-satoken/issues) before reporting a problem. Include your OS, backend, versions, steps and expected versus actual behavior. Remove credentials and personal data from logs and screenshots.

Keep a pull request focused. Add a regression test for a fix and screenshots for a UI change. Edit the Vue sources in `blog-vue`. Stop any running previews before running the three commands above from `blog-go`. List checks you ran and any that remain unverified.
