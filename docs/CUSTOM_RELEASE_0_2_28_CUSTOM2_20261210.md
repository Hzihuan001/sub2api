# 0.2.28-custom.2 生产发布记录

日期：2026-12-10（Asia/Shanghai）

## 发布内容

新建 API Key 时增加厂商分类卡片，包含 Anthropic、OpenAI、国产模型和其他。首选分组会按所选厂商分类筛选，备用分组仍能按配置顺序选择，也允许跨分类备用。编辑已有 Key 时保留现有路由。创建过程中切换分类会清空已选首选和备用分组，避免提交与当前选择不匹配的路由。

## 版本与制品

- 上游基线：官方 `v0.2.28`，commit `aa5d53fe8`。
- 定制运行提交：`4496ba2f931d9e34d0014dc7997a673548aeebc8`。
- 版本与 tag：`0.2.28-custom.2`，`custom-0.2.28.2`。运行 tag 固定在运行提交，文档更新使用独立提交。
- 镜像：`ghcr.io/hzihuan001/sub2api@sha256:80d322c468df36ceccfeacc9697576e587cc83337e703dea3bb4e9a7a1e0f4a9`，平台 `linux/amd64`。
- 生产目标：主站 `ai.moshu.cloud` 与 L1 `api.tokenpulse.top`。COS 仍停止。

## 验证结果

- 71 项定向前端测试通过，覆盖密钥创建、厂商分类和主备分组编辑；TypeScript 检查、生产构建及 i18n 校验通过。
- 使用发布镜像通过隔离容器运维员设置权限验收。
- 两站在部署前完成请求排空和备份。备份目录为 `/opt/sub2api-backups/v0.2.28-custom.2-20261210T081852Z`，校验通过。
- 主站和 L1 均运行指定 digest，应用 healthy 且 restart 为 0。PostgreSQL 和 Redis 容器未重建，配置未改变，迁移账本分别保持 345 和 354 行，没有新增迁移。
- 两站本地及公网 `/health`、`/keys`、`/image-studio`、`/docs/tools/codex`、`/pelican-showcase` 均返回 HTTP 200；三个匿名受保护 API 检查均返回 HTTP 401。生产前端资源摘要与公网返回内容一致，包含新的密钥创建代码。
- 部署后记录到主站 162 条、L1 76 条推理请求。此次没有执行生产生图或已登录的新建 Key 操作，因此没有把这些行为计入线上验收。
- 两站生图队列各为 48 路执行、128 个排队位、最长等待 1200 秒，请求体内存预算每站 512 MiB，配置保持既有值。

## 已知状态与回滚

L1 主域名检查通过。备用域名 `api.moshu.cloud` 的公网 TLS 握手仍失败，直连源站的页面和健康检查正常。该域名问题早于本次发布。

应用镜像回滚目标为 `ghcr.io/hzihuan001/sub2api@sha256:f814032f47ab4a6a5c839082f5c46c0f2f26acae182d171bfc80570cd68ff70e`（`0.2.28-custom.1`）。本次未新增数据库迁移。回滚应用时保留当前 PostgreSQL、Redis 和业务数据，不要恢复旧数据库覆盖线上数据。
