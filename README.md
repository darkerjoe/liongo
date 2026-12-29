# Liongo

Liongo 是一个以 `core` 契约为核心、`internal/**` 为驱动实现、`liongo` 为统一门面的 Go 应用框架。

## 当前基线

```text
版本：v0.40.3
module：github.com/darkerjoe/liongo
Go：1.26+
```

## 文档

完整文档位于团队文档中心：

```text
C:\doc-workspace\liongo
```

入口：

```text
C:\doc-workspace\liongo\README.md
C:\doc-workspace\liongo\ARCHITECTURE.md
C:\doc-workspace\liongo\api\README.md
C:\doc-workspace\liongo\docs\test-guide.md
C:\doc-workspace\liongo\docs\deployment.md
C:\doc-workspace\liongo\docs\operations.md
```

## 约束

```text
core 定义契约
internal 提供驱动实现
domain 不依赖 application / infrastructure / interfaces
application 不依赖 infrastructure / interfaces
使用方不得直接 import internal
组件通过显式装配接入
```

## 版本

版本变更见 `CHANGELOG.md`；历史通过 Git、CHANGELOG 和 ADR 追踪。
