# 0.2.26-custom.2 生产发布记录（2026-12-01）

| 项目 | 已验证的值 |
| --- | --- |
| 官方基线 | `v0.2.26` / `9494105c7`，已通过 PR #7 合入 `custom/integration` |
| 生产运行源码 | `48fc2d58966f997da6bab99af39e424c7e6719c2` |
| 正式镜像 | `ghcr.io/hzihuan001/sub2api:0.2.26-custom.2`，`linux/amd64`，发布与验收使用同一摘要 `sha256:c50526adbeffc8ffaefa7f0df4a63fff1d0c6b262c45c4e341044925e7ff2377` |
| 应用回滚镜像 | `0.2.23-custom.4`，`ghcr.io/hzihuan001/sub2api@sha256:e9440f9e868ca25d939e9b868d91b7d023171a9f990486efd59a273a078eb54a` |
| 数据库迁移 | 部署前后逐条核对迁移账本，主站 342 条、L1 351 条，记录及校验和一致 |

## 构建与隔离验收

- 常规 Docker 构建遇到 Docker Hub 和 Alpine 下载错误。采用本地已构建的运行层，从候选提交的 `git archive` 用 Go 1.27.4 编译 Linux 二进制，嵌入已用容器构建的前端。核对运行层的 Dockerfile、入口脚本及打包资源对比 `.1` 没有差异，镜像内版本、完整提交、OCI revision 和 PostgreSQL 18.7 客户端均核对通过。
- 候选源码的全量后端 `-tags=unit` 和 `-tags=integration` 测试均通过。前端 450 个文件、3,891 项测试、TypeScript、i18n 和生产构建通过。ESLint 有 2 条警告、0 条错误。后端 golangci-lint 报告 38 条诊断，均可追溯至生产基线。定制架构合同、Compose 格式和 Git 差异检查通过。
- GHCR 镜像按上述摘要拉回后通过隔离 operator 验收，覆盖角色权限、管理 API Key、WebSocket 和重启后的数据读取。隔离 PostgreSQL 健康检查改为 TCP 探测，避免把初始化阶段仅开放的 Unix socket 判为应用可连接。
- 同一镜像在隔离主站和 L1 使用模拟上游通过生图及参考图编辑。验证了图片完整性、客户端断线后以原 API Key 找回、L1 重启后的结果恢复、重复请求不产生额外的上游调用或扣费、跨 Key 隔离、上游截断返回 502，以及每笔成功请求在主站和 L1 分别结算。

## 生产切换

- 部署前备份位于 `/opt/sub2api-backups/v0.2.26-custom.2-20261130T162952Z`。两站 PostgreSQL dump、恢复清单、应用数据、Compose 和 OpenResty 配置已归档，14 个文件通过 SHA-256 复验，两份数据库备份均通过 `pg_restore --list` 检查。
- 排空主站和 L1 在途请求后依次切换两个应用。两站运行表中的镜像摘要，容器为 healthy，重启次数为 0。核对了原有 PostgreSQL 和 Redis 容器的 ID 与启动时间，OpenResty 配置已恢复并通过 `nginx -t`。COS 处于停用状态。 [发布手册](../deploy/CUSTOM_RELEASE_RUNBOOK.md#application-only-deployment-to-active-targets)

## 生产验收

- 主站 `ai.moshu.cloud` 与 L1 `api.tokenpulse.top` 的健康检查、首页、生图工作台、密钥、Codex 指南和测智展示页面均返回 HTTP 200。匿名访问受保护的管理和密钥 API 返回 401。
- 使用临时 L1 API Key 验证模型列表，通过 L1 → 主站 → 真实上游生成一张 `gpt-image-2` 1K 图片。首次响应返回 HTTP 200，图片为 737,584 字节。使用同一 API Key 查询原操作，返回正文与原响应逐字节一致。主站和 L1 各生成一条用量和计费记录，分别为 0.030 和 0.035 美元。临时验收凭证已撤销。
- L1 备用域名 `api.moshu.cloud` 在部署前后均出现公网 CDN TLS 握手失败。本地和 VPS 均复现，使用同域名直连 OpenResty 源站时首页、健康检查和工作台返回 HTTP 200。
