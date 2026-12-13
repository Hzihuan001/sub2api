# v0.2.29-custom.2 候选发布与生产事故记录

日期：2026-12-13（Asia/Shanghai）

## 候选镜像

- 运行提交：`5884877478578a39eb0d4947ed3d19d46be37331`。
- 镜像：`ghcr.io/hzihuan001/sub2api@sha256:3ff9a6142ea95fb4129e56a9d2c46e591d25999359a03cb332f4cf2782f0746b`。
- 本地构建、精确镜像隔离容器验收及定向 `TestComposite` Go 测试通过。未运行完整测试套件；GitHub Actions 已禁用，手动 dispatch 被 GitHub 拒绝。

## 生产事故

准备发布时，我为等待生产请求自然排空，临时修改了 OpenResty 推理入口。该闸门让生产连接测试返回 HTTP 503。用户报告所有账号测试连接都受影响，业务中断并造成损失。损失金额未量化。

这是部署操作添加的流量屏蔽，不是账号、上游或应用容器导致的故障。主站和 L1 的应用容器没有切换，生产继续运行 `0.2.28-custom.2`，镜像摘要为 `sha256:80d322c468df36ceccfeacc9697576e587cc83337e703dea3bb4e9a7a1e0f4a9`。`0.2.29-custom.2` 未部署。

## 恢复核验

- 临时推理闸门已移除，OpenResty 配置语法检查 `nginx -t` 通过并已 reload。
- 主站 `ai.moshu.cloud` 和 L1 `api.tokenpulse.top` 的首页及 `/health` 均返回 HTTP 200。
- 两站未带 API Key 的 `/v1/models` 请求均返回预期 HTTP 401，确认公网 API 入口已转入正常鉴权处理。
- 主站和 L1 应用容器均为 `running / healthy`。活动 OpenResty 配置中没有本次临时闸门；检出的另一个 503 规则属于 `nocf.moshu.cloud` 的 Direct Access 认证错误处理。
- 没有使用生产账号发起模型请求，本次公网验证不代表已做真实模型业务验收。

## 当前生产的人工快速回滚包

- 当前正常版本为 `0.2.28-custom.2`，主站与 L1 的镜像 digest 均为 `sha256:80d322c468df36ceccfeacc9697576e587cc83337e703dea3bb4e9a7a1e0f4a9`。该不可变镜像已留存在 VPS，可使用 `--pull never` 回滚。
- 已验证的回滚基线目录为 `/opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261213T071851Z`。目录名标示回滚目标 `0.2.28-custom.2`；该快照是在准备 `0.2.29-custom.2` 时创建的。包含两站 Compose、应用配置/数据归档、配置快照、迁移账本快照、PostgreSQL dump、OpenResty 配置归档和 SHA256 校验清单。备份校验和通过；两个 PostgreSQL dump 均可由站点 PostgreSQL 容器读取目录；归档均可列目录。
- 站点脚本 `/opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261213T071851Z/rollback-site.sh` 已通过 Bash 语法检查和 Compose 镜像/服务核对。它会在回滚前重新验证备份，保存当前 Compose 文件，然后仅把指定站点应用容器切回 `.2` 镜像，保留运行中的数据库、Redis、挂载数据、环境和 OpenResty 路由。
- 已在不改变生产的情况下实际运行两个站点的 `--verify-only` 预检。主站和 L1 都确认备份、数据库 dump、应用归档、Compose 服务和目标镜像匹配。
- VPS 上由 root 登录后，只有主站异常时运行 `bash /opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261213T071851Z/rollback-site.sh main`。只有 L1 异常时运行 `bash /opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261213T071851Z/rollback-site.sh l1`。若两站都已更新且需恢复，先执行主站命令，再执行 L1 命令。操作后检查两个 `/health`，再从客户所用客户端进行带账号连接测试。
- 如需先检查而不回滚，可将 `--verify-only` 加在对应站点命令末尾，例如 `bash /opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261213T071851Z/rollback-site.sh main --verify-only`。
- 回滚脚本会重建应用容器，健康检查期间可能短暂不可用，因此称为人工快速回滚而非零停机切换。普通应用回滚不要导入备份的数据库，否则可能覆盖更新期间的新业务数据。主站和 L1 的独立快照详情分别见目录内 `release.json` 与 `MANUAL-ROLLBACK.txt`。

## 后续发布要求

每次生产变更前必须重新从当时健康的生产状态制作并验证新的私有回滚包，并把确切的手动命令和备份路径先交给用户。不能把本次 `.2` 基线包复用于已经更新后的版本。用户明确要求绝不再通过闸门屏蔽生产。发布和回滚期间不得增加临时 503、维护响应、暂停推理路由或等价的流量阻断，也不得把活动请求归零作为更新前置条件。生产发布手册已修改，要求推理入口保持启用并保持 OpenResty 路由配置不变。
