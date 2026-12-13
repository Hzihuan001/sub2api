# Upstream upgrade PRs

### 2026-12-13 — 生产发布事故与运维要求

- v0.2.29-custom.2 部署准备期间的临时 OpenResty 推理闸门导致用户账号连接测试返回 503，用户报告业务受到影响并造成损失。闸门已移除，生产仍运行 `0.2.28-custom.2`。
- 后续发布禁止通过 503 闸门、维护响应或暂停推理入口排空生产流量；生产推理入口必须持续开放。主站和 L1 的首页、健康检查返回 200，匿名 `/v1/models` 返回预期 401。[候选发布、事故及恢复记录](CUSTOM_RELEASE_0_2_29_CUSTOM2_20261213.md)

### 2026-12-13 — 0.2.29-custom.2 候选镜像已发布，未部署

- 运行提交 `5884877478578a39eb0d4947ed3d19d46be37331`，镜像 `ghcr.io/hzihuan001/sub2api@sha256:3ff9a6142ea95fb4129e56a9d2c46e591d25999359a03cb332f4cf2782f0746b`。镜像构建、精确镜像隔离验收及定向 `TestComposite` 通过，未执行全量测试。
- 生产发布因临时推理闸门引发 503 而中止。生产仍为 `0.2.28-custom.2`；后续发布遵循本文件所述的生产入口持续开放要求。 [候选发布与事故记录](CUSTOM_RELEASE_0_2_29_CUSTOM2_20261213.md)
- 已在 VPS 保存当前正常主站和 L1 的人工回滚包，目录名标明基线 `0.2.28-custom.2`，并验证校验和、PostgreSQL dump、归档及回滚脚本。操作路径和手动命令见[候选发布与事故记录](CUSTOM_RELEASE_0_2_29_CUSTOM2_20261213.md)。后续每次生产变更都必须重新按当时正常版本生成并交付新的回滚包信息。

### 2026-12-13 — upstream v0.2.29 已合入集成主线（尚未部署）

- 官方 tag `v0.2.29`，commit `b0d97176144fddc6e860a011bb43e10397650165`；在 `upgrade/upstream-v0.2.29` 上与 `0.2.28-custom.2` 集成基线合并，版本标记为 `0.2.29-custom.1`。
- 纳入 GPT-6.3 Astra 模型、提示词与定价；自定义 OpenAI API Key 中转的 Fast/Ultrafast 档位计费控制；OAuth 自动重置卡窗口选择；新旧模型推理强度规范化；按实际映射模型生效的冷却调度修复。
- 保留现有定制路由、权限、生图中继/恢复、并发保护、提示词审计和 Pelican 路径。Kiro AWS Region 是官方 `v0.2.29` 实现，按官方保留；Kiro 积分单价估算是本地定制，按用户要求移除界面、保存和校验。
- 对比共同基线 `aa5d53fe81509314f371d53e3b3aa6495ac88b00` 与 `upstream/main`（v0.2.29），`backend/migrations` 无文件差异。冲突已解决并检查未留冲突标记、`git diff --check` 通过。PR #9 已合入 `custom/integration`，集成提交 `1e0b18c7660784647448639ae147d67baca2f6a4`。未运行构建或测试，未部署生产；生产仍为 `0.2.28-custom.2`。
- [候选详细说明](CUSTOM_RELEASE_0_2_29_CUSTOM1_20261213.md) · [官方发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.29)

### 2026-12-10 — upstream v0.2.28 定制增量 0.2.28-custom.2 已部署

- 基于已部署的 v0.2.28 定制主线 `0.2.28-custom.1`，增加 API Key 创建时的厂商分类选择，并保留按顺序配置首选/备用分组的现有路由能力。运行提交 `4496ba2f9`，tag `custom-0.2.28.2`。
- 主站和 L1 使用镜像 `ghcr.io/hzihuan001/sub2api@sha256:80d322c468df36ceccfeacc9697576e587cc83337e703dea3bb4e9a7a1e0f4a9`。无新增数据库迁移。定向前端测试、类型检查、构建、i18n 和精确镜像隔离验收通过。 [生产发布记录](CUSTOM_RELEASE_0_2_28_CUSTOM2_20261210.md)

### 2026-12-09 — upstream v0.2.28 已部署（0.2.28-custom.1）

- 官方 `v0.2.28`（commit `aa5d53fe8`）已合入当前定制主线。运行提交 `49432ac28b8e08b1e9b37a78806caa0b430610da` 保留定制功能，并修复运维员设置页权限提示和保存成功后的错误提示。
- 主站和 L1 已部署相同 GHCR 镜像摘要 `sha256:f814032f47ab4a6a5c839082f5c46c0f2f26acae182d171bfc80570cd68ff70e`。新增迁移 `242z`、`243`、`9010` 均通过验证，原迁移账本保留。
- 前端 453 个测试文件/3969 项测试、Go 全量测试、隔离容器运维员浏览器验收及双站公开页面和健康检查通过。发布后核查了两站真实推理和生图记录。 [生产发布记录](CUSTOM_RELEASE_0_2_28_CUSTOM1_20261209.md) · [上游发布说明](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.28)

### 2026-12-01 — 0.2.26-custom.2 已部署

- 主站和 L1 已部署基于 v0.2.26 的运行源码 `48fc2d589`。同一 GHCR 镜像完成隔离 operator、双站生图和真实生产生图验收。迁移账本、备份和 L1 备用域名 TLS 状态见发布记录。 [生产发布记录](CUSTOM_RELEASE_0_2_26_CUSTOM2_20261130.md)

### 2026-11-30 — upstream v0.2.26 已合入集成主线（0.2.26-custom.1）

- 官方 tag `v0.2.26`，commit `9494105c7`；候选分支 `upgrade/upstream-v0.2.26`，源码版本 `0.2.26-custom.1`。合并基于当前 `0.2.23-custom.4` 定制主线，原有定制模块及宿主接入保留。
- 上游 `v0.2.23..v0.2.26` 的 `backend/migrations` 无新增、修改或删除；候选保留合并基线和定制迁移，本次无新增迁移。
- 前端完整测试 450 文件/3,891 项、生产构建、类型/i18n 检查和定制隔离合同检查通过。Go `test ./... -count=1` 全量通过。Docker 候选镜像构建通过，隔离容器 `/setup/status` 与 `/` 返回 HTTP 200。golangci-lint 未安装。
- 候选提交 `fc65d00bb` 已通过 PR #7 合入 `custom/integration`，GitHub 合并提交为 `834dbb4cd`。尚未部署生产，主站和 L1 生产版本保持不变。镜像/本机容器检查不包含线上部署验收。

### 2026-11-21 — 0.2.23-custom.4 生图任务和本地图片保留期已部署

- 新完成的任务记录和工作台图片下载保留 1 小时，图片到期后由启动时扫描及每小时清理的 worker 删除。升级前任务保留其原有 `ExpiresAt`，本次未批量缩短既有任务的期限。
- 实现位于 `backend/internal/service/image_task.go`、`image_task_local.go` 和 `backend/cmd/server/wire.go`。文件系统访问使用任务目录根句柄约束路径。主站和 L1 已部署版本 `0.2.23-custom.4`，digest `sha256:e9440f9e868ca25d939e9b868d91b7d023171a9f990486efd59a273a078eb54a`。全量 lint 的 38 条既存诊断与 `.2` 基线一致，增量 lint 无新增。 [功能日志](CUSTOM_FEATURE_LOG.md)；[生产发布记录](CUSTOM_RELEASE_0_2_23_CUSTOM4_20261121.md)

### 2026-11-21 — 生图工作台界面已部署

- 基线与远端 `custom/integration` 的 `6bfb19d29` 一致。工作台任务记录折叠位于 `ImageStudioView.vue` 和中英文 `imageStudio.ts`，已随 `0.2.23-custom.4` 部署到主站和 L1。 [功能日志](CUSTOM_FEATURE_LOG.md)；[生产发布记录](CUSTOM_RELEASE_0_2_23_CUSTOM4_20261121.md)

### 2026-11-21 — v0.2.23 定制增量发布

- `0.2.23-custom.2` 运行提交 `95653e29d0adfa1313ad0840186b87e56286ae38`。同步图片转发的签名、暂存和账本逻辑集中在 `backend/internal/imagerelay` 与 `openai_image_relay` 服务文件。升级清单保护模块及关键宿主入口。
- 主站和 L1 生产部署及实际生图验收已完成。 [生产发布记录](CUSTOM_RELEASE_0_2_23_CUSTOM2_20261121.md)

### 2026-11-10 — upstream v0.2.20 — 合并、发布与生产部署完成

- **上游/源码**：官方 `v0.2.20` / `dab829a4e9b7d1cc307189aea8b0319eb29e29d0`；定制升级分支 `upgrade/upstream-v0.2.20-20261109`，运行提交 `eb069def5b0dbcdd8f85f4294fa20434a6537015`，tag `custom-0.2.20.1`。
- **制品**：`ghcr.io/hzihuan001/sub2api@sha256:f3a21007c4a9a2e5941435dffadaf5467b2dbd2a4db400baad0e165150578693`，版本 `0.2.20-custom.1`，`linux/amd64`；本地构建后推送并按 digest 拉回验收。没有宣称 GitHub Actions 执行成功。
- **冲突处理**：解决 27 个文本冲突并保留定制 providers、权限、Pelican 和 worker 接入；接入 MCP OAuth、请求体预算/超时、Gemini、管理员密钥和图片尺寸路由；修复 Grok 诊断/目录回填与 Responses usage 保留。
- **迁移**：新增 `249_mcp_oauth.sql`。主站 334→335，L1/COS 343→344；仅该迁移新增，旧文件名和 checksum 均未改变。
- **生产**：main → L1 → COS 已逐站更新同一 digest；应用 healthy/restart 0，PostgreSQL/Redis 容器未重建。三站公网 `/health` 与 `/pelican-showcase` 均返回 200。备份、自然排空、UI 检查和限制见 [`.20` 发布记录](CUSTOM_RELEASE_0_2_20_CUSTOM1_20261110.md)。
- **插件化评估**：Pelican 可作为编译期 provider/feature 拆分候选，需统一 handler/API、管理 UI 和 scheduled-test worker 注册边界；账号授权、调度、结果持久化和计费继续由宿主负责。


### 2026-10-30 — P0 鹈鹕执行与调度租约候选（未发布）

- 新增 `PelicanTestExecutor` 分组绑定适配器，普通连接测试保持官方路径。
- 新增 9006 追加迁移：计划租约、活动 run、失败状态、结果 run_id/唯一索引；仓库使用 `FOR UPDATE SKIP LOCKED` 和 lease/run CAS，失败记录和退避不会形成每分钟请求风暴。
- 当前已通过静态合同、前端回归、Docker backend-builder Go 编译、Pelican/调度相关 Go 单测和临时 PostgreSQL 9005/9006 重复迁移检查；双 worker 竞争、真实 runner/结果幂等、旧镜像读取和隔离 Compose 尚未通过，因此不得加入 `patch_branches`、升级 PR、生产镜像或生产环境。
- 生产基线仍为 `0.2.19-custom.2`。

### 2026-10-30 — P0 鹈鹕展示批量读取（未发布）

- `PelicanShowcaseReader` 已接入，按分组批量读取并在 SQL 中限制每组结果，降低公开页 N+1 查询风险；旧适配器保留回退。
- 候选提交 `f760c1b7b`；Docker 编译/定向单测通过，完整 Compose 与页面请求验收尚未完成，仍不得推送生产。

### 2026-10-30 — P0 隔离三站 Docker 验收（未发布）

- 本地完整镜像构建成功；隔离主站/L1/COS 均 healthy，三个 health 端口 200，Compose config 通过；三套 PostgreSQL 均完成 9005/9006 字段检查。
- 临时三站容器/卷和应用镜像已清理；旧会话孤儿容器占用共享网络，网络未强制删除。
- 双 worker 竞争、真实 runner/结果幂等仍未完成，候选继续禁止加入 `patch_branches`、升级 PR 或生产。
- 已新增并编译验证 scheduled lease integration contract；真实 Testcontainers 执行需宿主 Docker socket，完成前仍不得发布。
- 结果保存失败保护已补入：租约运行不会在结果未持久化时提前 finalize，提交 `3c90e3310`。
- 真实 Testcontainers PostgreSQL/Redis lease 集成已通过（约 189 秒），覆盖双 worker claim、错误 token CAS 和重复 finalize；测试资源已清理。
- Runner 失败结果行为测试已加入并通过 Docker 定向 Go 测试，验证失败不静默丢弃且会推进下一次调度。
- 旧镜像 `0.2.19-custom.2` 读取追加 9005/9006 后重启兼容验收通过，health 200 且无 panic；临时资源已清理。
- 真实 lease 集成已补充结果 `run_id` 重复写入检查并通过，确认不会产生重复结果记录。

### 2026-10-30 — 阶段 A：ownership 登记与孤儿路径门禁（未发布）

- `pelican-showcase`、9005 迁移、批量生图后端/前端路径已加入功能清单和升级保护路径；后端新增稳定 FeatureID。
- `scripts/custom_contracts.py` 新增 orphan-custom-sources 检查，合同检查通过（8 modules/15 groups）；Python 合同测试 19/19，Pelican 前端 API 测试 1/1，前端类型检查通过。
- 审计发现 Pelican 运行路径仍需 `GroupScopedTestAdapter`、失败退避、lease/CAS 和幂等 run_id；这些未完成前不得进入 `patch_branches`、升级 PR、镜像或生产。候选源已保存为本地提交 `1e2f67ed4`，仍未推送。
- 当前生产基线仍为 `0.2.19-custom.2`，本轮只做阶段 A 清单/门禁，未推送或部署。


### 2026-10-30 — 七轮模块化审核定稿（第 5–7 轮追加）

- **边界门禁**：新增 orphan-custom-sources 与 manifest/contracts/feature 清单一致性检查；`pelican-showcase`、`9005` 迁移和 image-studio 实际队列/计费路径登记前不得进入升级分支。
- **运行门禁**：鹈鹕执行必须显式传递 group；调度失败退避、lease/CAS、幂等 `run_id`、批量展示读取和旧镜像读取/重复迁移测试全部列为 P0 证据。
- **发布门禁**：升级 PR 必须运行 Compose 配置、隔离 health、HTTP/SSE、迁移、回滚和敏感信息检查，并生成不可变 evidence manifest；任何 skipped/unknown 或 P0 证据缺失只生成 blocked draft，不得 push/deploy。
- **当前状态**：本轮仅更新文档，未修改生产。当前生产基线仍是 `0.2.19-custom.2`；未提交鹈鹕候选不能当作发布基线。
- **权威方案**：[`CUSTOM_GATEWAY_OPTIMIZATION_PLAN_20261101.md`](CUSTOM_GATEWAY_OPTIMIZATION_PLAN_20261101.md)；旧七轮方案见[归档索引](CUSTOM_PLAN_ARCHIVE_20261101.md)。


### 2026-10-29 — v0.2.19 route compatibility hotfix

- 官方 `v0.2.19` 将角色权限路由 `/admin/roles` 纳入主线，导致旧定制 manifest 与官方路由重复，前端在挂载前失败。
- `8020d226a` 在 `mergeCustomRoutes` 中只对同路径、同名称的 host route 做幂等复用；不同名称的路径冲突仍阻断启动并暴露错误。
- 已验证 31 项角色路由/菜单集成测试、前端类型检查、183 个生产动态资源、三站健康接口。
- 发布镜像：`ghcr.io/hzihuan001/sub2api:0.2.19-custom.2@sha256:5dfe6d4208edb477ea1f6e5980e0f4dd08c317b22c4fa89ad344ffc6112fecdd`。
- 已重新部署主站、L1、COS；回滚前 compose 备份：`/opt/sub2api-backups/v0.2.19-custom.2-route-fix-20261029T0145Z`。


### 2026-10-29 — upstream v0.2.19

- **上游**：`v0.2.19` → `dece26153621959ccd7635814f4b2d08304e681a`。
- **基线**：`custom/integration` `86ae08dbb450eb1090c2a076c3d8da7865ac7cf7`。
- **冲突**：Ent Group/Mutation/Runtime 的图片计费字段、账号处理器和测试服务构造签名、Gemini/Geminicli 模型目录、OpenAI 网关调用、模型白名单同步组件；均按最小范围保留定制并补入官方能力。
- **检查**：后端全包编译、前端 `vue-tsc`、定向 63 项前端测试、Docker i18n 4 项、Linux/amd64 镜像构建、三站隔离 Compose 和公网健康检查通过。
- **定制保留**：角色权限、提示词审计、Moshu 生图/批量任务、Key/分组路由、直连入口、品牌文案及使用记录增强。
- **发布决定**：已创建 `custom-0.2.19.1` 并发布。
- **镜像**：`ghcr.io/hzihuan001/sub2api:0.2.19-custom.1`，摘要 `sha256:6f2e1c26aa491b67a038dd8ae98f9cc092c3aed5c38df8eed571ba7f388b5621`。
- **部署**：主站 → L1 → COS 顺序完成；三站 healthy/restart 0，首页和 `/health` HTTP 200，关键启动错误扫描无匹配。
- **回滚证据**：旧应用摘要 `sha256:80adc97b50213ba840e68d6c13b932701cff294f04fb5dcd291ffe12b63f49e6`；部署前备份标识 `v0.2.19-custom.1-20261028T191356Z`，PostgreSQL dump 列表和 SHA256 已校验（主站按应用实际 `sub2api` 数据库重做）。

### 2026-10-27 — 共享指针：受控直连入口已上线

最新增量请读取 `D:/projects/sub2api-direct-access-20261027/docs/CUSTOM_PROJECT_STATUS.md`、`CUSTOM_DIRECT_ACCESS_20261027.md` 与 `deploy/direct-access/README.md`。入口代码 `4e746e82d` / `direct-access-20261027.1`，文档闭环 `c59f4c533` 已推送 `custom/integration` 和功能分支。`nocf.moshu.cloud` DNS only + HTTPS + 用户授权侧车已部署，用户 ID 4 已开通，本地48项/真实PG权限集成与生产免费验收通过；主站/分站应用仍 `.18.4`，没有重启或重建。旧树原文与其他修改保留，不从本树整树覆盖最新集成。


<!-- moshu-image-studio-20261027-diagnostics:start -->
> **2026-10-27 生图工作台错误排查与共享文档同步**：本轮为 `.18.4` 部署后的只读错误排查和文档更新，运行版本、源码标签及正式镜像不变，没有重新部署。用户最终说明 `Failed to fetch` 出现在生成过程中；浏览器进度请求失败不等于后台任务已取消，先检查任务列表，避免盲目重复提交。尚未确定该错误的单一根因。
>
> 权威工作树 `D:/projects/sub2api-image-batch-16refs-20261026`，分支 `codex/image-batch-16refs-20261026`；运行源 `1524aa0985f432df19c9144c726224d2852308d6`，不可变标签 `custom-0.2.18.4`，正式镜像 `sha256:80adc97b50213ba840e68d6c13b932701cff294f04fb5dcd291ffe12b63f49e6`。本次诊断文档提交 `28159e883499df18d6f0ef7819e500eab95a5896`，不代表新增运行版本。
>
> [本轮诊断](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_IMAGE_STUDIO_DIAGNOSTICS_20261027.md)、[项目状态](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_PROJECT_STATUS.md)、[共享功能日志](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_FEATURE_LOG.md)、[主线同步说明](D:/projects/sub2api-image-batch-16refs-20261026/docs/UPSTREAM_SYNC.md)。此旧树仅追加诊断入口，原文与其他会话未提交修改全部保留；后续以权威文档的检查范围和证据边界为准，勿用旧树整树覆盖。
<!-- moshu-image-studio-20261027-diagnostics:end -->


<!-- moshu-image-studio-custom-0.2.18.4-shared-pointer:start -->
> **2026-10-27 批量生图最新共享入口（已部署三站）**：当前正式版本为 `0.2.18-custom.4`。共享参考图只上传一次，后台再分配到各个普通单图并发任务；GPT-image 单图、批量共享和逐条参考图仍最多16张，其他模型及整组总量限制按各自能力执行。请求绑定错误已细分，原始参考图字节、质量及图片尺寸行为保留。旧日志仅确认两次400，不能据此锁定用户那次调用的具体原因。
>
> 权威工作树 `D:/projects/sub2api-image-batch-16refs-20261026`，分支 `codex/image-batch-16refs-20261026`；运行源 `1524aa0985f432df19c9144c726224d2852308d6`，不可变标签 `custom-0.2.18.4`，正式镜像 `sha256:80adc97b50213ba840e68d6c13b932701cff294f04fb5dcd291ffe12b63f49e6`。文档收尾提交 `a56bf0c0208f885e4fe4c4e3c2c5eebcfbca81d4`。后续先核对该工作树和最新集成引用，不从旧树整树覆盖发布。
>
> [项目状态](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_PROJECT_STATUS.md)、[共享功能日志](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_FEATURE_LOG.md)、[本轮发布验收](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_RELEASE_0_2_18_CUSTOM4_20261027.md)。此旧树仅追加共享指针，原文、旧维护记录以及其他会话未提交修改全部保留；旧发布段落作为历史阅读，勿覆盖其他会话工作。应用回退目标为 `.18.3`，保留现有业务数据及迁移记录。
<!-- moshu-image-studio-custom-0.2.18.4-shared-pointer:end -->



> **2026-10-26 批量参考图最新共享入口（已部署）**：三站已运行 `0.2.18-custom.3`，GPT-image单生图、批量整组统一参考图、批量逐条参考图均最多16张；其他模型仍按各自上限。运行源 `c2dbbe786e844ee1df77bfd710ebaf438f625126`，标签 `custom-0.2.18.3`，正式镜像 `sha256:cb1c937d398989ccff2256b0bf7a7a51c7b63405f8dd5a267a1cd50f47e7b7ac`。发布分支 `codex/image-batch-16refs-20261026` 与远端 `custom/integration` 已普通快进至文档收尾 `c8d14a1183f73cdefa28e698f45bbaf8f8c730b5`。
>
> 本轮记录位于 `D:/projects/sub2api-image-batch-16refs-20261026`：[项目状态](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_PROJECT_STATUS.md)、[功能日志](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_FEATURE_LOG.md)、[发布验收](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_RELEASE_0_2_18_CUSTOM3_20261026.md)。前端92项、后端unit及正式镜像16图mock验收通过；三站healthy/restart0、批量入口3/3与应用资源12/12匹配。无后端运行时/迁移/配置变化，应用回退目标`.18.2`。旧树仅追加此共享指针，原维护记录、其他会话未提交代码及文档完整保留；后续先核对最新远端，不从旧树整树覆盖发布。


> **2026-10-26 生图工作台最新共享入口（已部署）**：三站已运行 `0.2.18-custom.2`，GPT-image参考图上限16；Nano/Gemini14、Seedream10和未知模型4保持。运行源 `879a99a22e47a303604927104a6f67329dcd3b38`，标签 `custom-0.2.18.2`，正式镜像 `sha256:c90609bc4546ec309a980929ec8f28eef3cef236022dd698700920439ce78412`。发布分支 `codex/image-studio-16refs-20261026` 与远端 `custom/integration` 已普通快进至文档收尾 `10b452931592de432db312ffc0a94972c1b89666`。
>
> 本轮权威记录位于 `D:/projects/sub2api-image-studio-16refs-20261026`：[项目状态](D:/projects/sub2api-image-studio-16refs-20261026/docs/CUSTOM_PROJECT_STATUS.md)、[功能日志](D:/projects/sub2api-image-studio-16refs-20261026/docs/CUSTOM_FEATURE_LOG.md)、[发布验收](D:/projects/sub2api-image-studio-16refs-20261026/docs/CUSTOM_RELEASE_0_2_18_CUSTOM2_20261026.md)。三站healthy/restart0，工作台入口3/3、相关JS资源9/9与验收镜像一致；无后端运行时/迁移/配置变化，兼容应用回退目标`.18.1`。本旧工作树仅追加此共享指针，其他会话未提交修改完整保留；下方旧发布坐标为历史，后续先核对最新远端，不从旧树整树覆盖发布。

The custom integration branch is intentionally separate from the plain
upstream-tracking branch. Create it once after the isolation refactor:

```powershell
git switch --create custom/integration <tested-custom-commit>
git push --set-upstream origin custom/integration
```

The canonical upstream mirror ref recorded in `custom/manifest.yml` is
`upstream/main`. The official remote currently exposes `main` (not
`mainline`); keep this metadata aligned if the upstream repository changes its
default branch. Release synchronization still selects immutable `vX.Y.Z` tags.

`.github/workflows/upstream-sync.yml` checks the official `v*` tags weekly
and can also be started manually. It creates `upgrade/upstream-vX.Y.Z`, merges
the selected official tag, applies the ordered `patch_branches` list from
`.github/upstream-sync-manifest.yml`, runs generated-code, migration and test
checks, then opens a draft pull request. A conflict or failed check produces a
blocked draft PR with logs. The job never builds, publishes, or deploys an
application image.

The workflow uses read-only token permissions by default and grants write
access only to the sync job that publishes the upgrade branch and draft PR.
It pins Go from `backend/go.mod`, Node from `.nvmrc`, and pnpm 9.15.9 before
running generation, backend tests, frontend typecheck, and lint. Git merge and
fetch failures are handled explicitly so an unrelated command failure cannot
be silently treated as a successful upgrade.

The default tag lookup selects only stable `vX.Y.Z` tags. A pre-release may be
selected only by supplying `upstream_tag` (or `-UpstreamTag`) explicitly. The
upstream merge is committed before the first custom patch, and every patch is
merged and committed independently. This keeps `MERGE_HEAD` out of the next
merge and makes each patch boundary visible in the draft PR history. Keep
`patch_branches` empty until a feature branch is recreated from
`custom/integration`, contains only that feature's commits, and has passed its
own Docker/CI acceptance; old historical feature branches must not be reused.

For an offline or PowerShell-driven run, the default is a metadata-only dry
run:

```powershell
pwsh -NoProfile -File scripts/sync-upstream.ps1
```

Only an explicitly requested local upgrade creates a branch. Keep the working
tree clean and review the report before pushing:

```powershell
pwsh -NoProfile -File scripts/sync-upstream.ps1 `
  -UpstreamTag vX.Y.Z -Apply -RunChecks
pwsh -NoProfile -File scripts/sync-upstream.ps1 `
  -UpstreamTag vX.Y.Z -Apply -RunChecks -Push -CreatePr
```

The script has no deployment path. Production release remains a separate,
manually approved workflow.

## Project handoff and change history

Before starting an upgrade or a new customization, read
[`CUSTOM_PROJECT_STATUS.md`](CUSTOM_PROJECT_STATUS.md) for the current branch,
release, feature boundaries, production state and upgrade gates. Append every
custom change and every upstream upgrade to
[`CUSTOM_FEATURE_LOG.md`](CUSTOM_FEATURE_LOG.md); do not rewrite historical
entries. These documents contain no credentials or server secrets and are the
stable context for a new maintenance session.

The current `patch_branches` list is intentionally empty. Do not add old
historical branches: they mix deployment and merge history and are not safe to
replay. A feature branch may be added only after it is recreated from
`custom/integration`, contains one isolated feature domain, and passes its own
tests and Docker acceptance. Until then, the sync workflow still provides the
upstream merge, conflict report, range-diff and quality gates, but a human must
review the custom feature boundaries before merging the draft PR.

## 2026-10-30 — 当前定制模块化状态

- 生产仍为 `0.2.19-custom.2`；本地鹈鹕测智分组归属改造尚未发布。
- 历史四轮/七轮审核方案见[归档索引](CUSTOM_PLAN_ARCHIVE_20261101.md)；当前基础现状、顺序和门禁见[持续优化方案书](CUSTOM_GATEWAY_OPTIMIZATION_PLAN_20261101.md)与[计划表](CUSTOM_GATEWAY_OPTIMIZATION_TRACKER_20261101.md)。
- `patch_branches` 暂不新增；先完成 feature contract、adapter 和独立验收，再把新的分支纳入自动升级补丁栈。


### 2026-10-30 — 故障转移调度门槛复核（未发布）

本地候选在无显式分组故障规则时不再把进程内 `openaiModelTransient` 当作跨请求账号暂停条件。验收脚本同时区分粘性会话（成功备用继续使用）和新会话（仍尝试主账号），避免把预期的会话连续性误判为账号停用。当前改动尚未推送或部署，生产仍为 `0.2.19-custom.2`。

