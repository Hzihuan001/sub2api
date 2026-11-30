# 0.2.26-custom.2 生产发布准备（2026-11-30）

| 项目 | 已验证的值 |
| --- | --- |
| 官方基线 | `v0.2.26` / `9494105c7`，已通过 PR #7 合入 `custom/integration` |
| 候选运行源码 | `48fc2d58966f997da6bab99af39e424c7e6719c2` |
| 正式镜像 | `ghcr.io/hzihuan001/sub2api:0.2.26-custom.2`，`linux/amd64`，发布与验收使用同一摘要 `sha256:c50526adbeffc8ffaefa7f0df4a63fff1d0c6b262c45c4e341044925e7ff2377` |
| 当前生产和应用回滚镜像 | `0.2.23-custom.4`，`ghcr.io/hzihuan001/sub2api@sha256:e9440f9e868ca25d939e9b868d91b7d023171a9f990486efd59a273a078eb54a` |
| 数据库迁移 | 对比当前生产源码，迁移文件无差异。生产预检账本为主站 342 条、L1 351 条 |

## 构建与隔离验收

- 常规 Docker 构建遇到 Docker Hub 和 Alpine 下载错误。采用本地已构建的运行层，从候选提交的 `git archive` 用 Go 1.27.4 编译 Linux 二进制，嵌入已用容器构建的前端。核对运行层的 Dockerfile、入口脚本及打包资源对比 `.1` 没有差异，镜像内版本、完整提交、OCI revision 和 PostgreSQL 18.7 客户端均核对通过。
- 候选源码的全量后端 `-tags=unit` 和 `-tags=integration` 测试均通过。前端 450 个文件、3,891 项测试、TypeScript、i18n 和生产构建通过。ESLint 有 2 条警告、0 条错误。后端 golangci-lint 报告 38 条诊断，均可追溯至生产基线。定制架构合同、Compose 格式和 Git 差异检查通过。
- GHCR 镜像按上述摘要拉回后通过隔离 operator 验收，覆盖角色权限、管理 API Key、WebSocket 和重启后的数据读取。隔离 PostgreSQL 健康检查改为 TCP 探测，避免把初始化阶段仅开放的 Unix socket 判为应用可连接。
- 同一镜像在隔离主站和 L1 使用模拟上游通过生图及参考图编辑。验证了图片完整性、客户端断线后以原 API Key 找回、L1 重启后的结果恢复、重复请求不产生额外的上游调用或扣费、跨 Key 隔离、上游截断返回 502，以及每笔成功请求在主站和 L1 分别结算。真实上游生产验收在切换后执行。

## 生产预检与切换

- 主站 `ai.moshu.cloud` 与 L1 主域名 `api.tokenpulse.top` 的健康检查、首页、生图工作台、密钥和测智展示页面均返回 HTTP 200。两个应用容器均为 healthy，重启次数为 0。COS 处于停用状态。
- L1 备用域名 `api.moshu.cloud` 经金盾 CDN 的公网 TLS 握手失败，VPS 和本地均复现。本地逐一探测了 DNS 返回的两个边缘节点，均未完成握手。使用同域名直连 OpenResty 源站，健康检查和工作台返回 200。备用入口恢复后需单独复验。
- 主站和 L1 的部署前备份已完成，目录为 `/opt/sub2api-backups/v0.2.26-custom.2-20261130T095724Z`。两站 PostgreSQL dump、恢复清单、应用数据、Compose 和 OpenResty 配置已归档，14 个文件通过 SHA-256 复验。
- 主站和 L1 主入口已具备切换条件，当前尚未切换。执行切换时按发布手册重新确认备份时效，排空待处理请求和图片任务，范围包括 L1 向主站的转发。按摘要切换两个应用后，复核版本、健康、迁移账本和真实生图。应用回滚使用表内的旧镜像。 [发布手册](../deploy/CUSTOM_RELEASE_RUNBOOK.md#application-only-deployment-to-active-targets)
