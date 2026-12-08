# Changelog

## v0.5.0 (2026-12-08)

### Added

- FileSystem：local、S3 兼容、OSS 原生驱动
- 文件上传、切片上传/断点续传、文件缓存、图片 Resize/Thumbnail
- `app.API()` / `app.CLI()` / `app.Request(name)` 入口
- 集中配置、插件/驱动注册

### Fixed

- 原生 multipart 完成后校验整文件 SHA-256
- 图片解码默认 50MP 上限
- CLI 驱动参数错误返回 error，不再 panic/os.Exit
- 请求体上限改为 App 级
- S3/OSS 普通 Put/Create 内存上限
- 文件系统错误判断统一

### Documentation

- 项目评估报告、改进实施文档
- FileSystem、S3/OSS、插件开发指南
