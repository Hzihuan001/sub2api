# 定制功能日志

### 2026-12-15 — 视频成品自定义域名与 307 交付，生产版 .6

- 创建和查询时保留原签名路径及查询串，只替换匹配的视频链接域名。主站和 L1 可以重复处理同一链接。客户端从 Cloudflare Worker 下载，网关不跟随成品跳转。直接返回二进制的供应商无法使用该方式。
- 已覆盖普通及 `generations` 路径、五种上游跳转、内容响应不读正文、跨 Key 隔离、嵌套结果识别与只计费一次。原生 Grok 的受信任签名链接由客户端访问。主站和 L1 已上线，真实付费视频与 206 仍待验收。[发布记录](CUSTOM_RELEASE_0_2_29_CUSTOM6_20261215.md)

### 2026-12-13 — v0.2.29 已合入集成主线并清理 Kiro 积分单价定制（尚未部署）

- 合并 GPT-6.3 Astra、OpenAI 自定义中转档位计费、OAuth 自动用卡 5h/7d 独立触发、推理强度规范化和模型映射/透传冷却修复，原有 API Key 厂商分类及主备分组能力继续保留。
- Kiro AWS Region 配置属于上游官方功能，保留官方实现。移除本地 Kiro 积分单价估算字段、前端表单和账号创建/编辑校验；既有用量中的 Kiro Credits 记录仍按上游功能处理。
- 已随 PR #9 合入 `custom/integration`，提交 `1e0b18c76`。尚未部署，也未运行构建或测试。生产版本仍为 `0.2.28-custom.2`。 [合并记录](CUSTOM_RELEASE_0_2_29_CUSTOM1_20261213.md)

### 2026-12-10 — API Key 创建按厂商分类选择分组

- 创建 API Key 时显示 Anthropic、OpenAI、国产模型和其他四类厂商卡片，首选分组列表随分类过滤。备用分组仍可按顺序选择，支持跨分类备用和既有主备路由功能；编辑已有 Key 不显示分类卡片，也不重置现有路由。新建时切换厂商会清空首选分组和备用分组。
- 已随 `0.2.28-custom.2` 部署至主站和 L1。71 项定向前端测试及精确发布镜像隔离容器验收通过。 [生产发布记录](CUSTOM_RELEASE_0_2_28_CUSTOM2_20261210.md)

### 2026-12-09 — 0.2.28-custom.1 运维员设置权限和保存提示修复已部署

- 运维员打开无权限设置区域时，不再触发无权限请求和错误提示；有权限的设置保存成功后，界面反馈和持久化结果保持一致。隔离容器浏览器验收通过。主站与 L1 已随上游 v0.2.28 部署此修复。 [生产发布记录](CUSTOM_RELEASE_0_2_28_CUSTOM1_20261209.md)

### 2026-12-03 — L1 分组管理新增上游倍率和毛利率

- 「上游倍率」取绑定账号的计费倍率。多个账号倍率不同时显示区间。「毛利率」按（分组默认费率倍数 − 上游倍率）÷ 分组默认费率倍数计算。没有绑定账号或分组费率为零时，毛利率显示为 `—`。
- 两列在 L1 管理员的分组管理页默认显示，可通过「列设置」隐藏。独立定价和用户专属倍率可能影响实际毛利率。 [生产发布记录](CUSTOM_RELEASE_0_2_26_CUSTOM4_20261203.md)

### 2026-12-01 — 0.2.26-custom.2 生图中继存储初始化重试已部署

- 生图中继私有存储初始化暂时失败后，每 5 秒可重试初始化，避免一次失败导致中继持续不可用。后台维护会恢复扫描待结算结果，已有图片查询和幂等键协议沿用现有接口。主站和 L1 已部署，生产真实生图、同 Key 找回和两站独立计费通过。 [生产发布记录](CUSTOM_RELEASE_0_2_26_CUSTOM2_20261130.md)

### 2026-11-30 — upstream v0.2.26 合入集成主线（0.2.26-custom.1）

- 官方 `v0.2.26` 已合入定制升级分支，源码候选版本为 `0.2.26-custom.1`。保留现有生图链路、任务自动恢复、Key 分组路由和故障切换等定制功能，并吸收上游兼容性、用量、账号管理和界面更新。
- 上游从 `v0.2.23` 到 `v0.2.26` 没有新增或修改数据库迁移文件。
- 前端 450 个测试文件/3,891 项测试、i18n 校验、TypeScript 检查、生产构建和定制隔离合同检查通过。Go `test ./... -count=1` 全量通过；候选 Docker 镜像构建通过，本机临时容器的 `/setup/status` 与 `/` 均返回 HTTP 200。golangci-lint 未安装，生产未部署。
- 上游 v0.2.23..v0.2.26 没有 `backend/migrations` 文件差异；保留合并基线迁移与定制迁移，本次无新增迁移。
- 候选提交 `fc65d00bb` 已通过 PR #7 合入 `custom/integration`，GitHub 合并提交为 `834dbb4cd`。未构建生产发布镜像、未部署，主站与 L1 生产环境保持原样。

### 2026-11-21 — 0.2.23-custom.4 已部署 — 生图任务和服务器图片 1 小时保留

- 新完成的工作台异步任务及其服务器图片从完成时间起保留 1 小时。到期后不能通过工作台重新下载；本地清理 worker 在启动时扫描，之后每小时运行一次，过期文件最多额外保留不足 1 小时。扫描、读取和删除限制在图片任务目录根句柄内。
- 未确认提交的前端任务恢复窗口为 1 小时。
- 升级前已经完成的任务沿用原记录的 `ExpiresAt`，本次没有批量改写或提前删除这些任务。新任务和升级前任务的过期行为因此在短期内可能不同。
- 主站与 L1 已运行同一镜像 digest `sha256:e9440f9e868ca25d939e9b868d91b7d023171a9f990486efd59a273a078eb54a`，版本 `0.2.23-custom.4`、提交 `0c480893031841801e6cfc943676095a95707125`。详见 [生产发布记录](CUSTOM_RELEASE_0_2_23_CUSTOM4_20261121.md)。
- 前端 445 个测试文件/3,787 项测试、类型检查、lint、构建、后端全量 unit/integration、增量 golangci-lint 和精确 digest 隔离 operator 验收通过。全量 golangci-lint 的 38 条既存 `errcheck/staticcheck` 与生产 `.2` 源码基线一致，本次增量诊断为 0。GitHub Actions 对本仓库已禁用。

### 2026-11-21 — 生图工作台任务记录折叠（随 custom.4 已部署）

- `image-studio` 单图作品库上方的生成任务改为可展开的摘要行，默认收起，以减少图片被任务列表向下挤的距离。需核对任务时可展开查看状态和继续查询。
- 工作台、任务找回和多语言相关的 58 项前端测试通过，TypeScript 类型检查及改动文件的 ESLint 检查通过。本地 Chrome 用 8 条模拟任务和 3 张作品复核，默认收起时首屏可见作品图片。
- 该界面已随 `0.2.23-custom.4` 部署到主站与 L1，详见 [生产发布记录](CUSTOM_RELEASE_0_2_23_CUSTOM4_20261121.md)。

### 2026-11-21 — 0.2.23-custom.2 同步生图转发与恢复

- 主站规范化结果并签发内部回执，L1 分块校验和暂存，两个站点独立结算。同步接口可用原幂等键重试或按操作 ID 查询，结果保存 15 分钟。
- 正式生产路由真实生图、原单查询和账本检查全部通过，隔离双站另验证重启、客户端断开、上游截断与重复提交。 [生产发布记录](CUSTOM_RELEASE_0_2_23_CUSTOM2_20261121.md)

### 2026-11-18 — 0.2.23-custom.1 — 官方主线合并与流式切换保护（三站已发布）

- 合并官方 `v0.2.23`，同步 GPT-6.2 Sol/Astra、渠道 Ultra Fast 计费倍率、Anthropic 缓存用量汇总和原始 Chat SSE 刷新优化。保留分组设置中的 Ultra Fast 请求参数说明 `service_tier=ultrafast`。
- 原生 OpenAI Responses 在首个有效输出前空闲超时最多切换一次；若已收到内容、用量、图片或搜索结果，则结束当前流，避免重放。流超时交给现有超时策略处理，避免重复触发 API Key 健康冷却。
- 保留 Key 路由、故障切换、图片任务自动找回及渠道测智。全量测试、正式镜像验收和三站发布通过，详见 [发布记录](CUSTOM_RELEASE_0_2_23_CUSTOM1_20261118.md)。

### 2026-11-18 — 0.2.22-custom.2 — 官方主线合并与定时测智超时修复（三站已发布）

- 合并官方 `v0.2.22`；保留 Key 路由、故障切换、渠道测智及生图任务自动找回。上游分组 Ultrafast 默认关闭；新增汇总重建登记，减少重建阻塞用量写入。
- 定时测智已超时的上游请求结束后，独立保存失败结果、释放租约并计算下次执行时间，仍受租约截止与 30 秒持久化上限约束。上游超时和已有失败退避保持原值。
- 重新验证后端、前端与精确镜像，COS、L1、主站已完成生产切换。版本、备份、四域名验收和回滚证据见 [发布记录](CUSTOM_RELEASE_0_2_22_CUSTOM2_20261118.md)。

### 2026-11-13 — 0.2.21-custom.4 — 图片任务自动找回（三站已发布）

- 图片 POST 已成功、结果下载发生 TCP reset/EOF/HTTP/2 瞬时断流时，前端自动继续 GET 同一任务并按 3、6、12、24、48 秒退避，最大间隔 60 秒；不重新提交、不重复计费。
- 任务状态和请求快照跨刷新/卸载保留，用户停止等待只结束前端等待；结果可由同一任务继续找回，提示文案不再要求用户自行查询。
- `0.2.21-custom.4` 已使用同一不可变 digest 发布到主站、L1、COS；前端 442/3749、typecheck、lint、build、精确 digest operator 和三站 verify 通过。此前已验收的生图工作台/对话测试按要求不重复执行。
- 详细备份、逐站时间、页面矩阵、回滚坐标和边界见 [`CUSTOM_RELEASE_0_2_21_CUSTOM4_20261113.md`](CUSTOM_RELEASE_0_2_21_CUSTOM4_20261113.md)。

### 2026-11-13 — 0.2.21-custom.3 — 故障切换默认策略放宽（三站已发布）

- 新建 Key 路由故障规则默认只创建连续失败规则：连续失败阈值 6、冷却 60 秒。状态码、TTFT、SLA、超时和限流规则不再自动批量启用，用户添加对应规则后才生效；默认采样/时间窗口及冷却值同步调整为较宽松配置。已有持久化策略保持原样。
- 继续保留多分组在冷却期间的备用排序轮询、可用即返回前序分组和同组账号重试行为，避免所有组同时冷却时立即返回 `No schedulable account is available in the configured groups`。
- 版本 `0.2.21-custom.3` 已在主站、L1、COS 使用同一 digest 发布；前端 442/3748、后端 service/routes 定向测试、vet、精确 digest operator 及公网页面检查通过。
- 详细备份、逐站时间、迁移账本和验收边界见 [`CUSTOM_RELEASE_0_2_21_CUSTOM3_20261113.md`](CUSTOM_RELEASE_0_2_21_CUSTOM3_20261113.md)。

### 2026-11-11 — 0.2.21-custom.2 — GPT Image 2.6 生图组白名单补齐（三站已发布）

- 工作台代码已支持 `gpt-image-2.6-flare` 与 `gpt-image-2.6-sunburst`；本次发布补齐生产数据层的 OpenAI 生图组 `model_allowlist`，追加两个模型并保留原有 2.5/2.0 条目。
- 根因是 `.1` 镜像升级了代码但既有生产组白名单仍是旧配置，`/v1/models` 按组权限过滤后下拉框只能显示 GPT Image 2.5。迁移 `9009_custom_gpt_image_26_group_models.sql` 使用条件追加，重复执行不会产生重复条目。
- 主站、L1、COS 已运行同一不可变 digest `sha256:5d24cc7b12bb8da8ebc657a29a9e53041083b6d270e7e2b5075670f56430cd40`，容器健康检查、公开页面检查和精确 digest operator 验收通过。此前生图工作台/对话回归不重复执行。
- 详细部署、备份和验收边界见 [`CUSTOM_RELEASE_0_2_21_CUSTOM2_20261111.md`](CUSTOM_RELEASE_0_2_21_CUSTOM2_20261111.md)。

### 2026-11-11 — upstream v0.2.21 合并候选（尚未部署）

- 官方 `v0.2.21` 已从 `v0.2.20` 共同基线合入，候选版本为 `0.2.21-custom.1`。Claude Fable/Mythos 5.2、OpenAI cache write 30m/12h 字段与计费、请求体内存预算、Responses/WS 修复和前端更新已同步；定制插件化入口、图片同账号重试以及异步任务找回保持可用。
- 保留 `249_mcp_oauth.sql` 与 `9000`–`9008` 定制迁移，新增上游 `249_add_usage_logs_api_key_cost_index_notx.sql`、`250_openai_cache_write_ttl.sql`，尚未在生产数据库应用。
- 后端 unit/integration、golangci-lint、前端 442 文件/3736 测试、lint/typecheck/build 均通过；仅完成源码合并验证，未构建镜像、推送或部署，生产仍为 `0.2.20-custom.2`。

### 2026-11-11 — 图片任务断线找回候选（尚未部署）

- 图片流数据间隔候选默认值统一为 1800 秒；新增 HTTP/2 force-closed/lost、TCP reset 和 EOF 的同账号有限重试，不跨分组、不停用账号。客户端取消、DNS 错误和已有完整输出不重放。
- 新增异步图片任务的 Redis 原子幂等 claim、24 小时任务元数据、30 分钟绝对执行截止和 5 分钟结果保存预算。结果在 Redis 短暂不可用时可从 `/app/data/image-tasks` 的完整 checkpoint 找回；文件原子写入、48 小时惰性清理，并支持鉴权 Range 下载。
- 前端 IndexedDB 按用户/API Key 保存任务与请求快照；POST 黑洞仅使用同一幂等键做有限确认重试，GET 查询和完整图片下载自动有限重连；结果未知、失败或未能写入本地图库的任务保留人工继续入口。异步只覆盖 OpenAI/Grok generations/edits，Composite/Gemini 保留同步路径。
- 本候选尚未构建生产镜像或部署；三站当前仍运行 `0.2.20-custom.2`。完整边界、持久挂载预检和“上游 POST 已发出后无法断点续传/不能保证上游不重复计费”的限制见 [候选说明](CUSTOM_IMAGE_RECOVERY_20261111.md)。

### 2026-11-10 — 0.2.20-custom.1 — 官方 v0.2.20 合并与三站生产发布

- 官方 `v0.2.20` 已与 `.17` 定制改造合并；运行源码 `eb069def5b0dbcdd8f85f4294fa20434a6537015`，tag `custom-0.2.20.1`。`.17` 未独立部署，部署前生产仍为 `.16`。
- 三站运行同一镜像 `ghcr.io/hzihuan001/sub2api@sha256:f3a21007c4a9a2e5941435dffadaf5467b2dbd2a4db400baad0e165150578693`，healthy、restart 0。应用级更新，未重建 PostgreSQL/Redis，未改卷、网络或反代。
- 迁移仅新增 `249_mcp_oauth.sql`；旧账本行和 checksum 均保持不变。备份、逐站健康、浏览器页面和限制见 [发布记录](CUSTOM_RELEASE_0_2_20_CUSTOM1_20261110.md)。
- 已检查测智卡片渲染、分组筛选、刷新和 `xhigh` 编辑控件；未提交计划变更、未发起模型调用或付费生成。
- 模块化方向延续：Pelican handler/API、管理 UI、scheduled-test worker 需由同一编译期 provider/feature 边界注册；用户授权、调度、结果和计费仍由宿主负责。

### 2026-11-09 — 0.2.19-custom.17 — 测智作品校验与每日清理

- 默认 Pelican 题目要求直接在回复中交付完整 HTML/SVG 源码，并明确本次请求是独立会话，不查目录、不创建本地文件、不声称交付文件、不运行测试。
- 默认题返回缺少完整 HTML 或闭合 SVG 时，结果保留原文但记录为失败；老的无源码成功记录在公开卡片显示“未交付源码”，不再显示“已完成”。
- 应用启动时补清理当天零点前的 Pelican 结果；之后按配置时区每日 00:05 清理前一天及更早的 Pelican 结果，不影响计划和普通连接测试结果。
- Go 服务/仓储定向测试通过，前端展示回归 3/3 通过。发布与验证边界见 `.17` 发布记录。
- `.17` 镜像已推送并通过拉回容器验收；用户要求暂不更新生产，本站仍运行 `.16`。

### 2026-11-06 — 0.2.19-custom.16 — 本站实际测试结果与定时测智（已完成发布）

- 测智计划可选上游默认、低、中、高和 `xhigh` 推理强度，按最终模型能力决定是否发送参数。
- 默认测智提示词按要求固定为：`创建一个HTML，内容是SVG绘制一个鹈鹕骑自行车的2D动画，你不需要任何测试。`
- 修复 Responses 流客户端断开后的上游 usage drain/状态报告；显式 OpenAI incomplete 和缺少 Claude `message_stop` 时展示具体失败，而不是误报成功或错误重试。
- 迁移 `9007_custom_scheduled_test_thinking_effort.sql` 增加计划强度字段，默认 `default`。
- 完整验证结果、未通过的无关测试类别、镜像和生产逐站结果见 [`CUSTOM_RELEASE_0_2_19_CUSTOM16_20261106.md`](CUSTOM_RELEASE_0_2_19_CUSTOM16_20261106.md)。

### 2026-11-05 — 未发布 — 渠道测智可选推理强度 xhigh

- “渠道管理 → 渠道测智”中的渠道测智计划新增“推理强度”选项，包含上游默认、低、中、高和超高（`xhigh`），支持新建与编辑计划；普通连接测试不显示该设置。
- 后端允许保存 `xhigh`，并根据最终映射模型的能力决定是否将推理强度放入原生 OpenAI/Anthropic 请求。OpenAI 的 `xhigh` 限定于 GPT‑6.1 Sol/Terra；Kiro、OpenAI 兼容端点及不支持的模型不会收到该参数，沿用上游默认，避免参数错误。
- 架构清单已将相关接口、管理组件、回归测试和已有迁移 `9007_custom_scheduled_test_thinking_effort.sql` 归入 `pelican-showcase` 功能边界。
- 验证：后端服务及仓储定向测试通过（包括 xhigh 数据库写入/读取）；前端组件与 locale 测试 9 项通过，前端类型检查、架构合同检查和 `git diff --check` 通过。未执行全量生产构建或生产测试。
- 当前为未发布候选；本次没有推送或部署生产。

### 2026-11-04 — 0.2.19-custom.14 — 定时测试启用与渠道测智断流修复

- 修复定时测试计划启用时报 `next_run_at` 是 `timestamptz`、表达式却为 `text`：写入计划时间时显式 `::timestamptz`，停用时显式 `NULL::timestamptz`。
- 渠道测智的空流瞬时断连最多总尝试三次，带有限退避；支持 Responses 流在 `response.completed` 前结束的错误。部分内容已返回、HTTP 错误、取消及其他非瞬时失败不自动重试，以免重复输出/计费。
- 回归：真实 PostgreSQL 18 仓储集成测试及后端定向测试通过；隔离容器与拉回的 GHCR 不可变镜像验收通过。完整 service 测试包仍有一项既有、未改动路径的账号调度用例失败（`TestOpenAIAccountScheduler_SkipsAccountBlockedForRequestedModel`），不代表全量测试全绿。
- 生产：主站 `ai.moshu.cloud`、L1 `api.tokenpulse.top`、COS `cos.tokenpulse.top` 均部署 `0.2.19-custom.14`，同一镜像 `ghcr.io/hzihuan001/sub2api@sha256:2f76a571730141b6aec90638d814372d16552be3032303b1e401c8603719a922`。按自然空闲顺序执行，应用容器健康、重启数为 0，页面、静态资源、CSP、健康检查通过。
- 部署备份：`/opt/sub2api-deploy-backups/custom14-20261103T200305Z/`。只替换应用容器；数据库、Redis、业务卷、迁移记录和反代配置保持不变。
- 回滚目标：主站/L1 为 `sha256:433a235815bbc61ae215578238323cb92500984e9a22df899244ba3a15f9ca15`；COS 为 `sha256:f967d1f5519ff0b4f89ea595ef9618a8122810a4fde34fb73764a3fc0bc0f9f1`。只回滚应用镜像，不用旧库覆盖新数据。
- 页面验收说明：已发起在 Codex 面板打开主站渠道测智页，且完成公网 HTML/静态资源/CSP HTTP 核验；本轮 Computer Use 无法确定 Edge 当前 URL，未作视觉截图验收声明。

详细发布和测试记录：`docs/CUSTOM_RELEASE_0_2_19_CUSTOM14_20261104.md`。

### 2026-11-03 — 0.2.19-custom.13 — 渠道测智预览继承父 CSP 的修复（已由 .14 接续发布）

- 生产 `srcdoc` 继承宿主 CSP，导致全部内联作品脚本仍被拦截；`.12` 的本地测试未模拟父 CSP，不能作为生产动画已恢复的证据。
- 独立真实 Chrome 加父 CSP 后复现，给预览脚本设置当前宿主安全 nonce 的对照恢复三份真实作品动画且 CSP 违规归零。开始实现最小修复，保持全站 CSP、iframe sandbox 与下载内容不变。
- 最终源码已完成：10/10 单测、ESLint、类型检查、前端生产构建以及含父 CSP 的独立 Chrome 6 场景验收通过；不通过手工修改测试输出补 nonce。完整限制见 `.13` 发布记录。
- 用户已完成网络配置并恢复发布，正式入口为 `ai.moshu.cloud`、`api.tokenpulse.top`、`cos.tokenpulse.top`。源码 `c46975de0a3fe6649e0fbe421521bad948a1839c` 和标签 `custom-0.2.19.13` 已推送，镜像 digest `sha256:433a235815bbc61ae215578238323cb92500984e9a22df899244ba3a15f9ca15` 已发布；本地及精确发布镜像容器验收通过。
- 新备份 `/opt/sub2api-deploy-backups/custom13-20261103T104359Z/` 校验通过。发布前曾等待自然排空；该等待状态随后由 `.14` 部署收口。`.13` 成为主站和 L1 的 `.14` 回滚基线，COS 原 `.11` 是 `.14` 回滚基线。当前生产状态以本文件顶部 `.14` 条目为准；整个过程未改 DNS/CDN/反代。

### 2026-11-03 — 0.2.19-custom.12 — 渠道测智预览动画和瞬时读流重试（部分发布，后续由 .13 接续）

- **动画预览**：修复 SVG 片段丢失后置脚本及前置样式/脚本的问题；覆盖 JavaScript `matchMedia` 与 CSS `prefers-reduced-motion`；CSP 只移除作品真实 meta，不误删脚本文本；安全隔离与下载原文行为保持。
- **失败卡片**：主站近 24 小时日志有 40 条上游连接重置。对没有任何正文的响应读流 reset、EOF、timeout 最多重试一次；HTTP 状态错误、部分输出、用户取消和其他错误不重试。由于断开可能发生在上游已接收请求后，重试可能让上游重复计费。
- **验证**：前端测智预览回归 6/6、相关 ESLint/TypeScript 检查及 Docker Go 定向测试通过；首轮 headless 未覆盖父 CSP，后续发现生产仍会阻断脚本，不能据其宣称已恢复。全量前端 Vitest 为 3,533 通过、52 失败，失败位于未修改的 Grok 编辑弹窗和原生控件约束测试；本轮历史发布结果为主站 `.12`、L1/COS `.11`，后续进度见上方 `.13`。
- **备份**：`/opt/sub2api-deploy-backups/20261103085654/`；实际 `sub2api` 数据库及 L1/COS dump、站点数据、Compose、环境文件和 OpenResty 反代配置归档均完成校验。

### 2026-11-03 — 0.2.19-custom.11 — Kiro 测智提示词与停用计划修复（三站已发布）

- **Kiro SVG**：Kiro 的历史响应是完整 HTML/SVG，缺失的身体部件来自生成结果不稳定，不是下载或展示解析截断。默认渠道测智题目改为固定 `800x500` 视口，并明确要求完整主体、两条腿/脚、自行车全部部件和动画约束；空题目或旧默认题目会自动采用新题目，已有自定义题目不覆盖。
- **停用计划**：停用定时测试时清空 `next_run_at`、租约和活动运行 ID；运行中的任务完成后不会再次排入计划，避免页面隐藏后后台继续周期执行。
- **验证**：后端服务定向测试通过；前端渠道测智、标记解析和功能开关测试 10/10 通过；前端类型检查通过；仓储集成测试已完成编译检查，真实 Testcontainers 运行需在带 Docker socket 的集成环境执行。
- **生产核对**：三站 `/health` 和渠道测智页面返回 200；前端渠道测智资源均返回 200/11826 字节。生产主站的 Kiro 计划原先仍为启用，发布后已按用户已停用的意图将该计划设为 `enabled=false`，同时清空 `next_run_at` 和活动租约；GPT-企业、GPT-Pro 计划不受影响。
- **发布状态**：代码已推送到 `codex/v0.2.19-merge-20261029`，标签 `custom-0.2.19.11`；主站、L1、COS 已按顺序发布同一镜像，容器 healthy、restart 0，近 10 分钟未发现 panic、迁移失败或 NULL 扫描错误。
- **镜像/回滚**：`ghcr.io/hzihuan001/sub2api@sha256:f967d1f5519ff0b4f89ea595ef9618a8122810a4fde34fb73764a3fc0bc0f9f1`；部署前备份 `/opt/sub2api-deploy-backups/20261102190311/`；应用回滚目标为上一版 `sha256:b205c43132b6f4043dae8b969e184829072147954ac7a4eff2fedc4a78bb0f77`，不回滚数据库和业务卷。

### 2026-11-02 — 0.2.19-custom.10 — 渠道测智完整 HTML/SVG 展示修复

- **问题/原因**：完整 HTML 被展示页再次嵌套，浏览器将 SVG 外的 Markdown 围栏和模型说明文字排到作品旁边；下载原文正常。
- **修复**：展示解析独立为 `pelicanMarkup` 工具，正确处理代码围栏；完整文档在自身 `<head>` 注入 CSP，不再嵌套；去除 SVG 周围说明文本，保留动画脚本和样式。
- **提交/版本**：`41bcea058`，`0.2.19-custom.10`。
- **验证/发布**：展示解析回归 3/3、前端类型/i18n/生产构建通过；三站已按主站 → L1 → COS 发布，容器 healthy、restart 0，根页面、渠道测智页面和 `/health` 均返回 200。
- **镜像/回滚**：`ghcr.io/hzihuan001/sub2api@sha256:b205c43132b6f4043dae8b969e184829072147954ac7a4eff2fedc4a78bb0f77`；上一版回滚 digest `sha256:7ae9abc81414962d131cab4e407fbb8d7a082ad702ad83cb3c4604c0dde145b9`；备份 `/opt/sub2api-deploy-backups/20261102043212/`。
- **验收边界**：通用旧 operator-container-test 在生成旧式管理员 API Key 步骤收到当前权限密钥策略的 403；这属于验收脚本与现有密钥规则不兼容，不影响本次测智解析修复。三站实际版本、资源、健康和页面检查均通过。

### 2026-11-01 — 历史候选 — 渠道测智完整 HTML/SVG 展示修复

- **问题/原因**：部分 Kiro 返回完整 HTML 文档，展示页又把完整文档嵌入新的 `<body>`，导致浏览器把 SVG 外的 Markdown 代码围栏和说明文字排在作品旁边；下载原文不受影响。
- **修复**：提取逻辑独立到 `frontend/src/utils/pelicanMarkup.ts`，正确去除代码围栏；完整 HTML 在原文档的 `<head>` 注入 CSP，不再嵌套文档；预览时移除 SVG 周围的说明文本，保留动画脚本和样式。下载仍使用原始响应内容。
- **验证**：新增 3 项展示解析回归测试；前端 `vue-tsc --noEmit`、i18n 检查和生产构建通过。
- **发布状态**：已由 2026-11-02 的 `0.2.19-custom.10` 发布条目收口；该段保留原候选边界。

### 2026-11-01 — 0.2.19-custom.9 — Kiro 渠道测智 HTML 解析修复

- **问题/原因**：Kiro 结果是完整的 HTML/SVG，尾部还附带说明文字；客户端只截取起始标签，没有截断结束标签后的文本，导致说明被当作页面内容渲染。
- **修复**：`extractMarkup` 在首个 `</html>` 或 `</svg>` 结束处截断，动态 SVG/HTML 保持渲染，尾部解释不再覆盖作品。
- **验证/发布**：前端类型检查、渠道测智 API 与 i18n 测试、生产构建通过；三站已更新 `0.2.19-custom.9`，容器 healthy、restart 0，页面和 `/health` 检查通过。
- **镜像/回滚**：当前 digest `sha256:7ae9abc81414962d131cab4e407fbb8d7a082ad702ad83cb3c4604c0dde145b9`；上一版 digest `sha256:7bdb76eb4524776a8f38ab61db60d47f7ba9e997965ad88127ec2b2d32e25c9b`。

### 2026-11-01 — 0.2.19-custom.8 — 渠道测智分组顺序三站发布

- **需求/改动**：测智管理新增分组展示顺序面板，管理员可上移、下移并保存；顺序独立于普通分组排序，用户端渠道测智按该顺序展示。
- **实现**：新增 `pelican_showcase_group_order` 设置、管理员 GET/PUT 顺序接口及前端 API；用户端服务端统一应用顺序，新分组自动排在末尾。
- **提交/镜像**：提交 `c2b58647b`；镜像 `ghcr.io/hzihuan001/sub2api@sha256:7bdb76eb4524776a8f38ab61db60d47f7ba9e997965ad88127ec2b2d32e25c9b`，标签 `0.2.19-custom.8`。
- **测试/发布**：前端类型、i18n、渠道测智测试及后端 service/handler/server 定向测试通过；三站容器 healthy、restart 0，页面和 `/health` 检查通过。
- **回滚/清理**：保留上一版 `sha256:856e30df75551c3e903ec672fe492f8faab266c91b6eefa5771af757b90e5c3c`；清理更早镜像和构建缓存；备份 `/opt/sub2api-deploy-backups/20261031184758/`。

### 2026-10-31 — 0.2.19-custom.7 — WireGPT 风格渠道测智三站发布

- **需求/改动**：用户端渠道测智按 WireGPT 的分组横向作品栏布局调整；动态 HTML/SVG 结果直接在沙箱卡片中渲染；公共查询每组最多返回 50 条；管理员在“渠道管理 → 测智管理”页面直接进入完整定时测试配置。
- **提交/镜像**：提交 `5b49d2132`；镜像 `ghcr.io/hzihuan001/sub2api@sha256:856e30df75551c3e903ec672fe492f8faab266c91b6eefa5771af757b90e5c3c`，标签 `0.2.19-custom.7`。
- **测试**：前端类型检查、i18n 完整性、渠道测智 API/功能开关测试通过；前端生产构建通过；后端构建通过，原定时测试 NULL 租约修复回归保持通过。
- **部署/验收**：主站、L1、COS 已按顺序更新，三端 healthy、restart 0；根页面、渠道测智页面、测智管理页面和 `/health` 均返回 200。
- **清理/回滚**：清理更早旧镜像和构建缓存；保留上一版回滚 digest `sha256:23ef5cabe31db07f555bc9211850a93e6425712b1897c60fa9256ed0c1fba821`；备份目录 `/opt/sub2api-deploy-backups/20261031092218/`。

### 2026-10-31 — 0.2.19-custom.6 — 渠道测智修复与三站发布

- **需求/改动**：修复定时测试计划租约字段为 NULL 时的扫描错误；新增“渠道管理 → 测智管理”入口；用户端渠道测智按 WireGPT 风格仅展示分组，不显示账号身份，公共响应也隐藏 `account_name`。
- **提交/镜像**：`9c68acc92`（NULL 扫描修复）、`bf45548e2`（管理页面）、`46e75135b`（隐藏账号身份）；镜像 `ghcr.io/hzihuan001/sub2api@sha256:23ef5cabe31db07f555bc9211850a93e6425712b1897c60fa9256ed0c1fba821`，标签 `0.2.19-custom.6`。
- **测试**：前端 `vue-tsc`、渠道测智/功能开关 7 项测试、前端生产构建及 i18n 完整性测试通过；后端定时测试/渠道测智定向测试通过；新增 NULL 租约回归测试通过。
- **部署/验收**：主站 `ai.moshu.cloud`、L1 `api.moshu.cloud`、COS `cos.moshu.cloud` 已按顺序更新；容器 healthy、restart 0，三站根页面和 `/health` 均返回 200。
- **清理/回滚**：服务器清理更早旧镜像和无用构建缓存，仅保留当前镜像与上一版 digest `sha256:8377cdfdd22f47c6b4fb6bd3ba6a8db0217dc3b74af109729532c10fde30cbc5`；Compose 备份 `/opt/sub2api-deploy-backups/20261030190735/`。

### 2026-10-31 — 0.2.19-custom.5 — 渠道测智三站发布

- **需求/改动**：将用户端、管理员端和定时测试面板的可见名称统一为“渠道测智”；新增 `pelican_showcase_description` 设置，管理员可在系统设置中修改用户页面顶部说明，清空后恢复原默认文案。内部 Pelican 类型保持兼容。
- **提交/镜像**：提交 `5b647e25d`；`ghcr.io/hzihuan001/sub2api@sha256:8377cdfdd22f47c6b4fb6bd3ba6a8db0217dc3b74af109729532c10fde30cbc5`，标签 `0.2.19-custom.5`。
- **部署/验收**：主站 `ai.moshu.cloud`、L1 `api.moshu.cloud`、COS `cos.moshu.cloud` 已按顺序更新；三端 healthy、restart 0，公网 `/health` 返回 `{"status":"ok"}`。
- **备份/回滚**：Compose 备份 `/opt/sub2api-deploy-backups/20261030183023/`；回滚上一应用 digest `sha256:a70951a263a195e4184d8fa0f354f47ebc75de660f0ce2cf345c69b1a643f3f6`，不回滚数据库和业务卷。

### 2026-10-30 — 未发布 — 渠道测智改名与说明可配置

- 将用户端、管理员端和定时测试面板的显示名称改为“渠道测智”，内部 Pelican 标识和默认测试题保持兼容。
- 新增 `pelican_showcase_description` 设置，管理员可在系统设置中修改页面顶部说明；默认值为原说明，清空后自动恢复。
- 前端、后端定向测试和架构合同检查通过；尚未部署生产。


### 2026-10-30 — 未发布 — 鹈鹕展示按计划分组过滤

- 修复无鹈鹕测试计划的可见分组仍出现在用户端的问题。仅启用且绑定目标分组的计划参与展示；有计划无结果时显示等待状态。
- 后端 service/repository 定向测试通过；提交 `ba6e0dc08`。尚未部署生产。


### 2026-10-30 — 0.2.19-custom.4 — 鹈鹕测智可见性开关发布

- **镜像/提交**：`ghcr.io/hzihuan001/sub2api@sha256:a70951a263a195e4184d8fa0f354f47ebc75de660f0ce2cf345c69b1a643f3f6`，运行提交 `ee748e5e9`。
- **发布**：主站、L1、COS 三端统一使用该 digest，容器 healthy、restart 0；三站公网 `/health` 均 200。
- **功能**：系统设置可开启/关闭鹈鹕测智；默认开启，关闭后菜单隐藏、路由拦截、后端 404。
- **回滚**：上一应用 digest `sha256:5dfe6d4208edb477ea1f6e5980e0f4dd08c317b22c4fa89ad344ffc6112fecdd`。


### 2026-10-30 — 未发布 — 鹈鹕测智显示开关

- **需求**：让管理员像其他用户端功能一样开启或关闭鹈鹕测智页面。
- **实现**：新增 `pelican_showcase_enabled` 设置，默认 true；系统设置增加中英文 Toggle。关闭时隐藏侧边栏、拦截 `/pelican-showcase` 路由，并由后端 API 统一返回 404；计划、账号和历史结果保留。
- **验证**：前端类型检查、feature flag 6 项测试、前端生产构建和 Docker backend-builder 编译通过；公共设置契约字段已补齐。
- **发布状态**：未提交生产发布，生产继续运行 `0.2.19-custom.2`。


### 2026-10-30 — 未发布 — 无规则时保持账号可重试

- **原因**：故障切换 smoke 发现，同一 API Key 后续请求走备用账号同时受粘性会话和进程内模型瞬态冷却影响；数据库与 Redis 没有账号暂停状态。
- **改动**：模型瞬态状态仍记录失败 streak 和诊断信息，但不再作为普通请求的跨请求调度过滤条件。无显式分组规则时，5xx/52x/overload 只在当前请求内重试和切换；粘性会话仍保持已成功的备用账号，新的会话仍可重新尝试主账号。
- **验证**：本地完整镜像构建成功；`gateway-failover-smoke.ps1` 的 11 个场景通过，并覆盖同会话粘性、新会话重试、无 `overload_until` 三项断言。
- **提交/发布**：尚未提交、未推送、未部署；生产继续使用 `0.2.19-custom.2`。
- **回归边界**：受影响 service 定向测试通过；完整 admin handler/repository 回归仍有既有测试夹具和 Redis 临时端口失败，未归因于本次改动，未将全包回归标为通过。
- **兼容/回滚**：仅调度门槛和验收脚本变化，无数据库迁移；回滚恢复上一提交即可。



### 2026-10-30 — 未发布 — P0 鹈鹕执行边界与调度租约候选

- **执行边界**：新增 `PelicanTestExecutor`，执行前校验账号确实属于计划的目标分组，再复用官方账号测试传输；普通连接测试不改路径。
- **调度边界**：新增 9006 追加迁移、原子 `ClaimDue`、租约过期重领、`FinalizeRun` CAS、`run_id` 幂等结果和失败退避。失败不会直接 return，仍保存失败结果并推进下一次调度。
- **验证**：合同检查、Python 合同 19/19、Pelican API 1/1、Docker backend-builder Go 编译、Pelican/调度相关 Go 单测通过；临时 PostgreSQL 已重复执行 9005/9006 并核对新增列/唯一索引。双 worker、真实 runner/结果幂等、旧镜像和隔离 Compose 尚未完成。
- **发布状态**：仅本地候选，未推送、未构建生产镜像、未部署；生产仍为 `0.2.19-custom.2`。候选提交为 `9e3fdb748`，测试边界修复为 `6c34b98de`。

### 2026-10-30 — 未发布 — P0 鹈鹕展示批量读取候选

- **改动**：增加 `PelicanShowcaseReader`，按分组一次读取计划和结果，SQL 窗口函数限制每组结果；无批量适配器时保留旧的受控回退路径。
- **验证**：Docker backend-builder、定向 Go 单测、前端类型检查和合同门禁通过；完整 Compose/真实页面验收待执行。
- **提交/发布**：`f760c1b7b`，未推送、未部署。

### 2026-10-30 — 未发布 — P0 隔离三站 Docker 验收

- **结果**：完整候选镜像构建成功；三站隔离 Compose healthy，三个 health 地址均 200，Compose config 通过；三套数据库包含 9005/9006 预期字段，启动日志无 panic。
- **清理**：本轮容器/卷已删除；旧会话孤儿容器占用共享网络，网络保留以避免影响其他环境；临时应用镜像已删除。
- **发布状态**：本地验收通过，但双 worker 竞争、真实 runner 结果幂等仍未完成，未推送、未部署。
- **补充测试**：新增 scheduled lease integration contract，覆盖双 worker claim、错误 token、重复 finalize；当前仅完成编译验证，真实 Testcontainers 执行保留为发布门禁。
- **真实验收**：已在 Docker Desktop socket 上真实运行该 Testcontainers 集成测试并通过；临时 PostgreSQL/Redis 测试容器已自动清理。

### 2026-10-30 — 未发布 — P0 调度结果持久化失败保护

- **修复**：租约运行的结果保存失败时不再清除 lease；让租约自然过期后由其他 worker 重试完整执行，避免“请求已执行但结果未保存”后静默推进调度。
- **提交**：`3c90e3310`；未推送、未部署。

### 2026-10-30 — 未发布 — P0 Runner 失败结果行为测试

- **测试**：新增 `TestScheduledTestRunnerPersistsPelicanFailureAndAdvancesSchedule`，验证分组测试失败仍保存结果并推进调度。
- **验证/提交**：Docker 定向 Go 测试通过，提交 `00cd40be8`，未推送。

### 2026-10-30 — 未发布 — P0 旧镜像读取兼容验收

- **结果**：旧镜像 `0.2.19-custom.2` 在追加 9005/9006 结构后重启成功，health 200、无启动错误；临时数据库和容器已清理。

### 2026-10-30 — 未发布 — P0 结果 run_id 幂等验收

- **结果**：真实 Testcontainers PostgreSQL/Redis 集成重复写入同一 `plan_id + run_id`，返回同一结果 ID；测试通过，提交 `6dcaad42d`，未推送。

### 2026-10-30 — 未发布 — 阶段 A 完成 ownership 登记与孤儿路径门禁

- **改动**：登记 `pelican-showcase`、9005 迁移和批量生图实际后端/前端路径；补充 `.github` 功能元数据、后端 FeatureID 和升级保护路径。
- **门禁**：`scripts/custom_contracts.py` 新增 orphan-custom-sources 检查；Python 合同测试 19/19，合同清单检查 8 modules/15 groups，Pelican 前端 API 测试 1/1，前端类型检查通过。
- **方案调整**：扫描只覆盖生产源文件和迁移，排除测试/构建产物；漏登记的生产定制路径会阻断后续升级。
- **未完成**：Pelican 真实分组执行、失败退避、lease/CAS/幂等 run_id、批量结果读取尚未改造；无 Go/Docker 验收，因此候选提交 `1e2f67ed4` 仅保存在本地，未推送、未部署。


### 2026-10-30 — 未发布 — 深度解耦方案追加三轮审核

- **审核范围**：第 5 轮边界/主线冲突、第 6 轮运行时/数据/调度、第 7 轮测试/发布/证据链。
- **关键结论**：鹈鹕候选及 `9005` 迁移尚未登记，不能进入升级分支；真实执行必须携带目标分组；失败计划必须退避且使用 lease/CAS 与幂等 `run_id`；展示接口需要批量读取或受控缓存；Compose、旧镜像、迁移、SSE 和敏感信息检查必须成为发布门禁。
- **文档**：详见[归档的模块化方案](archive/20261101/CUSTOM_MODULARIZATION_REVIEWED_PLAN_20261030.md) 第 5–8 节；当前执行以[持续优化方案书](CUSTOM_GATEWAY_OPTIMIZATION_PLAN_20261101.md)为准。
- **状态**：本轮只更新方案和共享文档，无代码发布、镜像构建或生产部署；当前三站仍为 `0.2.19-custom.2`。


### 2026-10-30 — 未发布 — 鹈鹕测智改为按分组归属并启动深度模块化规划

- **需求**：用户端展示的测试结果必须属于具体分组，不能因为一个账号属于多个分组而重复展示；同时继续降低定制功能与官方主线的合并冲突。
- **Feature ID**：`pelican-showcase`；关联 `image-studio`、`key-routing`、`operator` 的解耦工作只做现状记录，本轮未迁移这些功能。
- **官方基线**：当前工作树基于 `v0.2.19` 定制代码；生产仍为 `0.2.19-custom.2`。
- **实现边界**：定时测试计划增加分组归属、测试类型和提示词；鹈鹕展示服务按 `plan.group_id` 聚合；管理员面板提供目标分组、Cron 间隔和提示词设置；普通连接测试保持账号级行为。
- **数据库/迁移**：新增候选迁移 `9005_custom_pelican_scheduled_test_kind.sql`，追加 `test_kind`、`test_prompt`、`group_id` 及索引；尚未在生产执行。
- **测试**：前端类型检查、生产构建、i18n 4 项和 `git diff --check` 通过；Go 后端编译、真实 PostgreSQL 迁移、Docker 验收待具备 Go/Docker 环境后执行。
- **提交/PR**：仅本地未提交，无 PR。
- **发布镜像**：无。
- **部署站点**：未部署；三站继续运行 `0.2.19-custom.2`。
- **回滚**：候选未进入生产，不涉及生产回滚；正式发布仍以 `0.2.19-custom.2` 为回退基线。
- **备注**：历史深度解耦计划见[归档文件](archive/20261101/CUSTOM_MODULARIZATION_NEXT_PHASE_20261030.md)。当前剩余工作按持续优化方案书 G7 执行，仍需逐步减少对官方定时测试、账号测试和管理员面板的直接依赖。


### 2026-10-29 — 0.2.19-custom.2 — 官方角色路由兼容修复

- **现象**：0.2.19 发布后页面空白，服务和静态资源均正常。
- **根因**：主线新增 `/admin/roles`，与 `operator` 定制功能重复注册；路由资源校验在 `app.mount('#app')` 前抛错。
- **改动**：路由适配层复用同路径、同名称的官方路由；不同名称冲突仍拒绝启动。这样后续主线吸收定制页面时无需删除定制 manifest，保持模块边界。
- **验证/发布**：类型检查通过，角色路由集成测试 31/31，通过镜像 `0.2.19-custom.2` 发布到主站、L1、COS；三站健康 200、容器 healthy/restart 0。


### 2026-10-29 — 0.2.19-custom.1 — 主线合并与生产发布

- **需求**：合并官方 v0.2.19，保留定制化功能，并完成三站发布。
- **Feature ID**：`operator` / `prompt-audit` / `image-studio` / `branding` / `usage-extras` / `key-routing`。
- **官方基线**：`v0.2.19` / `dece26153621959ccd7635814f4b2d08304e681a`；基线 `custom/integration` `86ae08dbb450eb1090c2a076c3d8da7865ac7cf7`。
- **实现边界**：官方 API Key 管理、图片按张计费、Grok/Gemini 目录、迁移 247/248；冲突集中在 Ent Group 字段、账号处理器兼容构造、模型同步组件和 OpenAI 网关，采用最小手工兼容补丁，保留角色、审计、生图、路由、直连和品牌层。
- **数据库/迁移**：保留官方新增迁移，使用现有数据库追加迁移；三站已核对 `247_scoped_admin_api_keys.sql`、`248_group_image_count_billing.sql`；未执行破坏性降级。
- **测试**：后端全包编译、前端类型检查、模型同步/Key 编辑 63 项、Docker 前端 i18n 4 项、三站隔离 Compose 健康检查通过。
- **提交/PR**：`99d8b8f63`、`a02e2f1b7`；分支 `codex/v0.2.19-merge-20261029` 已推送，`custom/integration` 已快进，标签 `custom-0.2.19.1`。
- **发布镜像**：`ghcr.io/hzihuan001/sub2api:0.2.19-custom.1` / `sha256:6f2e1c26aa491b67a038dd8ae98f9cc092c3aed5c38df8eed571ba7f388b5621`。
- **部署站点**：`ai.moshu.cloud`、`api.moshu.cloud`、`cos.moshu.cloud`；容器 healthy/restart 0，公网首页和 `/health` 均 HTTP 200。
- **回滚**：应用旧摘要 `sha256:80adc97b50213ba840e68d6c13b932701cff294f04fb5dcd291ffe12b63f49e6`；保留本轮新增迁移和业务数据。
- **备注**：Docker 构建曾发现并修复 `discovery_source` 前端 API 类型遗漏；当前工作树已清洁，后续合并优先复用此分支边界。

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


> **共享文档已推送（2026-10-26）**：文档提交 `b2ec356187dc74214c38a1a47e47b011228df074` 已同步工作分支与远端 `custom/integration`；[最新日志](CUSTOM_FEATURE_LOG.md)已收录 `.18.3` 当前功能及[此前安全清理记录](archive/20261101/CUSTOM_MAINTENANCE_20261026.md)。本次没有代码或生产变更，运行标签不动。


> **2026-10-26 批量参考图最新共享入口（已部署）**：三站已运行 `0.2.18-custom.3`，GPT-image单生图、批量整组统一参考图、批量逐条参考图均最多16张；其他模型仍按各自上限。运行源 `c2dbbe786e844ee1df77bfd710ebaf438f625126`，标签 `custom-0.2.18.3`，正式镜像 `sha256:cb1c937d398989ccff2256b0bf7a7a51c7b63405f8dd5a267a1cd50f47e7b7ac`。发布分支 `codex/image-batch-16refs-20261026` 与远端 `custom/integration` 已普通快进至文档收尾 `c8d14a1183f73cdefa28e698f45bbaf8f8c730b5`。
>
> 本轮记录位于 `D:/projects/sub2api-image-batch-16refs-20261026`：[项目状态](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_PROJECT_STATUS.md)、[功能日志](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_FEATURE_LOG.md)、[发布验收](D:/projects/sub2api-image-batch-16refs-20261026/docs/CUSTOM_RELEASE_0_2_18_CUSTOM3_20261026.md)。前端92项、后端unit及正式镜像16图mock验收通过；三站healthy/restart0、批量入口3/3与应用资源12/12匹配。无后端运行时/迁移/配置变化，应用回退目标`.18.2`。旧树仅追加此共享指针，原维护记录、其他会话未提交代码及文档完整保留；后续先核对最新远端，不从旧树整树覆盖发布。

> **2026-10-26 运维收尾共享入口**：生图 `0.2.18-custom.2` 的当前摘要已补齐；本地52个停止容器已清理，运行容器和全部卷保留。服务器编译/包缓存减少约0.92GB，未重启生产，三站健康200。[完整记录](archive/20261101/CUSTOM_MAINTENANCE_20261026.md)维护于归档目录，旧阶段历史保留。


> **2026-10-26 生图工作台最新共享入口（已部署）**：三站已运行 `0.2.18-custom.2`，GPT-image参考图上限16；Nano/Gemini14、Seedream10和未知模型4保持。运行源 `879a99a22e47a303604927104a6f67329dcd3b38`，标签 `custom-0.2.18.2`，正式镜像 `sha256:c90609bc4546ec309a980929ec8f28eef3cef236022dd698700920439ce78412`。发布分支 `codex/image-studio-16refs-20261026` 与远端 `custom/integration` 已普通快进至文档收尾 `10b452931592de432db312ffc0a94972c1b89666`。
>
> 本轮权威记录位于 `D:/projects/sub2api-image-studio-16refs-20261026`：[项目状态](D:/projects/sub2api-image-studio-16refs-20261026/docs/CUSTOM_PROJECT_STATUS.md)、[功能日志](D:/projects/sub2api-image-studio-16refs-20261026/docs/CUSTOM_FEATURE_LOG.md)、[发布验收](D:/projects/sub2api-image-studio-16refs-20261026/docs/CUSTOM_RELEASE_0_2_18_CUSTOM2_20261026.md)。三站healthy/restart0，工作台入口3/3、相关JS资源9/9与验收镜像一致；无后端运行时/迁移/配置变化，兼容应用回退目标`.18.1`。本旧工作树仅追加此共享指针，其他会话未提交修改完整保留；下方旧发布坐标为历史，后续先核对最新远端，不从旧树整树覆盖发布。

### 2026-10-26 — 既有代码改造与发布进度同步（最新共享入口）

- 完整记录以权威树 `C:/Users/a/.codex/worktrees/group-routing-current/docs/` 的[状态](C:/Users/a/.codex/worktrees/group-routing-current/docs/CUSTOM_PROJECT_STATUS.md)、[功能日志](C:/Users/a/.codex/worktrees/group-routing-current/docs/CUSTOM_FEATURE_LOG.md)及[`.18 发布报告`](C:/Users/a/.codex/worktrees/group-routing-current/docs/CUSTOM_RELEASE_0_2_18_CUSTOM1_20261024.md)为准，活动分支 `codex/v0.2.18-merge-20261023`。本目录保留其他会话内容，只同步共享入口。
- 已发布链路：`.13` 账号级避让、授权目录并集、完整优先级/管理员 Key 编辑 → `.14` 精确切组错误标签和受限 Responses 恢复 → `.16` 明确引用拒绝后的窄恢复 → `.18` 官方升级且保留七个定制模块。当前功能摘要已补齐 `account_v2`、迁移 `9000–9004` 与实际组原生计费；下方各阶段“未发布”保留为历史。没有把半开探测或实验性 `replay/` 写成已实现。
- 最近生产记录为 2026-10-24 三站统一部署 `0.2.18-custom.1`，运行源 `fc0d798bf2d6a08a074970d0485c567291e02660`、标签 `custom-0.2.18.1`，digest `sha256:d7f365d1ba40b6c159d4155f7fbc2773d01f0fe6015af7906ebbece500ba1837`；核对前文档基线为 `e5d4e8c16`。本次仅文档对齐，没有新增代码、配置、部署或测试结论，不移动运行标签。

### 2026-10-22 — 切组错误精确标记（开发共享指针，未发布）

- 最新补丁只在权威树 `C:/Users/a/.codex/worktrees/group-routing-current`：实际触发切组的已有事件写入目标组，错误详情独立显示；不把历史切组标签贴到后续备用组或本地错误。复用JSON，无迁移、无新增使用字段/错误行，计费和原统计不变。
- 后端定向、前端39项/类型/lint、模块契约及18项测试已通过。源码和详细记录见权威树同名文档；未提交、推送、构建或部署，生产和本地验收容器仍`.13`。本目录仅同步指针，其他会话源码未改。

### 2026-10-22 — `.13` 账号级Key路由与管理员完整编辑已发布（共享指针）

- 正式运行发布后，8份权威共享文档的收尾提交 `daf9153f438918acc8d1d46359ddfe2d0a1a88b1` 已推送工作分支及远端 `custom/integration`；运行标签未移动。后续会话同步远端后再开发，不以旧本地集成ref判断当前进度。
- 主站/L1/COS于北京时间13:35–13:39完成同一正式镜像部署，版本 `0.2.16-custom.13`，运行 `90804511dcfd57d9e99d7df470cfa05282182664`，标签 `custom-0.2.16.13`，digest `sha256:9d79c4378f3e4dc6dd4d1648cff7420947ccb7984a33d7bb2cbd11030c32c14f`。运行源码、集成分支/标签和GHCR已推送，非仅文档更新；文档收尾不移动运行标签。
- 本轮账号级避让、模型目录、优先级编辑及管理员复用完整Key编辑器一起上线；正式镜像本地33/33+5/5通过、48项资源清理成功。生产healthy/restart0，备份已验证，配置/数据服务保持、旧迁移全行不变，仅新增9003/9004，18份关键JS源站/公网SHA匹配。没有生产付费调用或实际回退；Actions仍422，走批准本地GHCR流程，不宣称CI、全provider或容量验收。
- 权威记录只在 `C:/Users/a/.codex/worktrees/group-routing-current/docs/` 的状态、日志、`.13`发布报告和同步/验收文档维护；下一会话从最新`custom/integration`继续。回退`.12`的account_v2语义限制已记录，不恢复旧库。本根目录仅更新共享指针，不覆盖其他会话源码；下方“未发布”是历史阶段。

### 2026-10-22 — 用户管理复用完整 Key 编辑器（开发共享指针，未发布）

- 权威活动树 `C:/Users/a/.codex/worktrees/group-routing-current` 已补完整管理员编辑入口，复用用户端共享表单与原生更新服务，保留所有者/订阅校验、用量及旧scope；修正切用户和迟到响应隔离。
- 前后端定向、类型/lint、模块契约/构建、本地真实HTTP5/5和浏览器保存重开通过。三站当前候选 `sha256:3be7acfaafd35211db0d2a0c927246bb3956ea73a7c8035110635e35a078b6f5`，入口18280–18282；原路由长连接证据属于此前候选。验收详情和源码边界见权威树同名文档及 `CUSTOM_KEY_ROUTING_STABILITY_ACCEPTANCE_20261022.md`；待用户人工验收，未推送/部署，无真实模型调用。

### 2026-10-22 — Key 账号路由稳定性收尾（开发共享指针，未发布）

- 最新活动树为 `C:/Users/a/.codex/worktrees/group-routing-current`，由归档快照 `4ca21d066` 恢复。修复无头断线与插件未发送证明的区分、SSE 回归断言及 1025+ 候选健康批读；测试/候选/本地验收证据维护在该树 `docs/CUSTOM_KEY_ROUTING_STABILITY_ACCEPTANCE_20261022.md`。
- 后端四包完整测试、runtime 边界、模块契约及前端类型/构建通过；Docker 路由账务 33/33、共享状态 11/11、三站 660 秒 SSE 3/3、稳定版往返 6/6 通过。`18280–18282` 已保留供人工验收。生产不变，用户本地验收前不推送或部署；不冒称全部 provider 或生产容量验证。本根目录的文档页面等其他会话改动未覆盖。

### 2026-10-20 — 已发布 `.12` Key 编辑器与独立故障切组（共享指针）

- 版本 `0.2.16-custom.12`、运行 `f42b02f9ea0f43c3e34d9bbf778cd9e450cb05b4`、标签 `custom-0.2.16.12`、digest `sha256:e6a53ec608abd463bfa41ccc6e939dca0175756adeb40e957ebe31a6b68c3610` 已完成主站/L1/COS 同镜像发布；原公共使用文档和生图等定制保留。
- 独立模块实现主备选择、TTFT/SLA/故障规则、模型限制与安全重放，按实际组原生计费；不再因自定义规则全局停账号。正式镜像主站 13/13、完整 service、前端 147 项通过；生产有限复核 healthy/restart 0、公共 JS 匹配源站，配置/数据服务不变，仅增迁移 9001/9002。
- 本次 Actions 实际 dispatch 422，未运行 CI；无生产付费模型，L1/COS 本地完整登录矩阵未执行。目录仍主组、计数重启清零和旧镜像忽略模型限制等边界均在报告中保留。
- 完整日志/发布/回滚只维护在活动树 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/` 下 `CUSTOM_FEATURE_LOG.md`、`CUSTOM_PROJECT_STATUS.md`、`CUSTOM_RELEASE_0_2_16_CUSTOM12_20261020.md`；此目录仅更新共享指针，不重置原预览源码，也不从旧树发布。

### 2026-10-16 — 已发布 `.8` 公共使用文档与 Key 提示删除

- 本目录最新版八工具教程、菜单/手机单选择器、CC Switch 下载页和 14 张图片已作为独立补丁移植到最新活动分支，连同 Key 范围提示删除发布；未整体复制旧 router，模块化角色入口保留。
- 版本 `0.2.16-custom.8`，标签 `custom-0.2.16.8`，运行 `46083426af6cf993b0dfd86767fc35df9977dd22`，digest `sha256:7eb13edccde298ea2b57721fd2581c8552291b81c65268c1b3f812a073d7647b`。源码、标签和镜像已推；主站/L1/COS 于北京时间 01:11–01:13 顺序部署完成，最终 healthy/restart 0，配置/数据服务/迁移保持，三站新文档及 14 图真实资源校验通过。
- 前端 106 项、类型/lint/构建、角色容器复验通过；首轮 PG 就绪竞争导致日志检查失败的记录保留，本次合成项目已回收。三站备份 verified、旧 `.7` 镜像保留，未回滚、未付费请求。
- 完整证据只维护在 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_RELEASE_0_2_16_CUSTOM8_20261016.md` 及同目录状态/日志。本目录旧源码未重置，不从这里发布；下方“仅本地”是原预览阶段历史状态。

### 2026-10-16 — 本地已验证（verified）— 菜单顺序调整及 CC Switch 下载入口

- **范围**：公共文档 `branding` 后续调整；仍在本根目录旧文档预览分支，版本/发布基线不变。只改 `DocumentationView.vue`、对应测试和共享文档。
- **菜单**：删除“接入其他工具”顶层入口，八工具顺序改为 Codex、Claude CLI、Claude Desktop、WorkBuddy、Trae、Cherry Studio、Zcode、OpenCode；桌面图标列表与手机单一文档下拉保持同序。手机可直接在创建令牌 / CCSwitch / 八工具间跳转，原 `/docs/tools` 默认 Codex 与深链接保持。
- **下载**：CCSwitch 的“安装 CC Switch”改为用户指定的 [CC Switch 下载页](https://ccswitch.io/zh/download)，移除 v3.18.0 固定平台直链，保留安全外链属性；未安装或下载客户端。其余教程内容和图片未改。
- **验证**：真实 mount + memory router **20/20**、定向 ESLint、`vue-tsc --noEmit`、`git diff --check` 通过；浏览器核对桌面菜单和下载 href，390px 真实单下拉选择 Claude Desktop 成功，临时 viewport 已恢复。没有运行真实 Key/模型请求。
- **构建复验**：`pnpm --dir frontend run build` 退出 0，含 i18n **3/3**；仍有原有 Browserslist、重复动态/静态引入及大 chunk 警告，未修改依赖或打包策略。
- **交接**：仅本地未提交/推送/部署，无迁移或新镜像；后续仍需将独立文档补丁移植到含 `.7` 的最新活动分支，禁止从旧根目录完整发布。本条覆盖前轮日志中的旧菜单顺序与“CCSwitch 正文不变”描述，不改写历史验证证据。

### 2026-10-16 — 本地已验证（verified）— 接入其他工具独立菜单与 Markdown 内容同步

- **需求 / Feature ID**：按用户原稿和参考菜单截图更新公共接入文档，归入 `branding`；只改公共文档，不影响认证、管理权限、模型网关、账务或生图功能。
- **来源 / 基线**：`G:/接入工具/接入工具.md`（SHA-256 `d82e84eb2f8b9e599e6202fa6a4634b2050995fae5eff937c2dd51dd299e8a49`）及同目录 14 张图片。本地文档工作区 `D:/projects/sub2api-custom`、分支 `codex/isolation-refactor-v0.2.13`、HEAD `c9dd2286d`；版本仍 `0.2.13-custom.6`，不作为生产发布起点。用户原稿的正文/代码作为资料使用，其中的 shell 命令未在真实用户配置目录执行。
- **实现边界**：`frontend/src/views/public/DocumentationView.vue`、同目录 `__tests__/DocumentationView.spec.ts`、`frontend/src/router/index.ts`、`frontend/src/assets/docs/tools/integrations/`。公开路由扩展为 `/docs/:topic?/:tool?`；原 `/docs`、`/docs/token`、`/docs/ccswitch`、`/docs/tools` 保持可访问。
- **用户可见行为**：左栏以文档图标列出 Codex → Claude CLI → WorkBuddy → Trae → Cherry Studio，顺序与 Markdown 一致，追加保留 Zcode、OpenCode、Claude Desktop；一次仅显示一份指南。桌面当前项高亮，手机有工具选择器。`/docs/tools` 和未知工具默认 Codex。创建令牌 / CCSwitch 两章正文保持不变；公共模型查询与地址说明改为文章末尾可展开内容。
- **内容校正**：修正 Windows Codex 的 `model_provider = "mmoshu"` 为 `moshu`；Claude 的 Windows 地址与 Unix 统一为 `https://ai.moshu.cloud`。Codex 保留前轮 `requires_openai_auth = false`、`supports_websockets = false`，provider 字段依据 [OpenAI 官方配置参考](https://developers.openai.com/codex/config-reference/) 核对；没有以官方模型可用性代替本中转账号的实际支持验证。模型示例按用户原稿保留。
- **图片**：WorkBuddy 3 张、Trae 5 张、Cherry Studio 6 张，逐张检查未发现明文 API Key/密码/token；源图、导入图和构建图片的 SHA-256 一致。Cherry 首张含历史第三方供应商地址，已加“以正文文字配置为准”说明；保留旧 Zcode/OpenCode 图片。没有上传至第三方服务或修改用户原始 Markdown/截图。
- **验证**：文档交互 Vitest **19/19**（真实 mount + memory router），另有文档入口安全 **7/7**、路由 guards/feature-access/title/WeChat 回归 **61/61**（合计 **87/87**）；定向 ESLint（页面/测试/路由）、`vue-tsc --noEmit`、完整前端生产构建（含 i18n **3/3**）、`git diff --check` 通过；12 个本地文档路由和 14 张新图 HTTP 200。浏览器检查桌面菜单及文章切换、390px 手机真实下拉切到 Cherry Studio、无横向溢出，临时 viewport 已恢复。构建仍有 Browserslist 数据旧、动态/静态重复引入及大 chunk 警告，未冒称全量 lint、全部前端测试或后端/Docker 门禁已执行。
- **提交 / 发布 / 数据**：仅本地，未提交/推送/打标签，无新镜像或部署；无数据库迁移、服务器配置修改和真实付费模型请求。前端预览地址 `http://127.0.0.1:4173/docs/tools`，无本地后端时公共设置/初始化 API 的连接失败属于预览限制，不是生产异常。
- **后续 / 回滚**：发布前将本次文档专属补丁移植至含生产 `.7` 的最新活动分支，再完成该基线验收；不能把本根目录旧源码覆盖到生产。未改变生产，无需生产回滚；本地变更可按独立文档补丁撤回，保留其他会话已有改动。

### 2026-10-15 — 主备 Key 提示删除及生产实测指针

- 活动工作树已移除常驻范围说明，实际限制和计费逻辑不变；21 项前端测试及类型/定向 lint 通过。未推送部署，生产 `.7` 不变。
- 用户创建管理员 Key 167，GPT-稳定→Kimi→DeepSeek。四次生成请求中 Kimi、DeepSeek 普通及 SSE 通过，实际组/倍率/账务正确，总扣费 $0.0007148；GPT 因主组上游 404/502/403 失败且零扣费，未自动修改配置。目录只返回主组，备用模型可直接调用；Key 保留待用户删除。完整记录见 `CUSTOM_PROJECT_STATUS.md` 与[归档路由记录](archive/20261101/CUSTOM_KEY_ROUTING_20261015.md)，本目录仅共享指针。

### 2026-10-15 — `.7` 已部署三站（当前共享指针）

- 主备 Key 与分组显式默认值已上线，运行 `f36de3d4a` / `custom-0.2.16.7`，发布/集成分支已推 `3ce7de3eb`，文档随后提交同步。GHCR digest `sha256:ec8860583ac3603fadc108e90b2036abf352d395b5035ee8f4cb51d1de66ac42` 本地/OVH 回拉一致；主站/L1/COS 于北京时间 21:42–21:45 顺序完成，最终 healthy/restart 0、版本/提交/digest 一致，旧迁移保持且仅新增主备扩展迁移。
- 独立 Docker 真实账务/额度、重启、`.6` 只读回退与恢复 `.7`、角色及限定本地浏览器检查通过；首次夹具配置失败、草稿未保存及生产无角色登录的边界保留。三站备份核验通过，未触发回滚；旧镜像禁止多组主组编辑/解绑，扩展表保留，不恢复旧库覆盖新业务。
- 完整证据只维护于 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_PROJECT_STATUS.md` 和 `CUSTOM_RELEASE_0_2_16_CUSTOM7_20261015.md`。Actions 无新 CI，SSE mixed、15 lint、P4 双跑矩阵及真实升级 PR 限制继续披露，无生产付费模型/长期监控。本轮 a/b 容器停止保留卷/证据，角色项目及临时浏览器代理/空网络回收，其他项目未动。

下方开发和旧版本条目都是历史阶段，不覆盖本条；本根目录源码不参与发布。

### 2026-10-15 — API Key 主备分组模块本地完成

- 在活动工作树新增 `key-routing`，主组模型缺失或账号全暂停时顺序选备用，按实际组计费；没有 Key 级 SLA 规则或跨组重播。独立策略/适配/存储/前端组件及升级接线门禁，扩展表不替换原 `group_id`。
- 后端定向回归、真实 PostgreSQL/Redis、挂载 HTTP/SSE 与实际组计费命令链及前端测试/构建通过；具体范围、后补边界测试与尚待 Docker 应用/浏览器/回退验收见[归档路由记录](archive/20261101/CUSTOM_KEY_ROUTING_20261015.md)。
- 当前仍未提交、推送、部署，三站生产 `.6` 不变；此前分组默认值编辑器改动保留。唯一源码位于 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom`，本根目录仅更新共享指针。

### 2026-10-15 — 分组规则直接编辑默认值（本地未发布）

- 用户要求去掉“沿用系统 / 自定义”，四类规则直接填写，缺失项预填默认；已有配置不变，清空字段补默认，保存后才生效。打开页面不自动改配置，后台协议与调度不变。
- 编辑器与真实分组页 59 项复验、其他相关 27 项、类型检查、受影响 ESLint、生产构建与 diff check 通过。具体工具链与构建提醒见活动工作树日志；本轮未提交、推送或部署，三站仍 `.6`。
- 维护源码仍为 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom`。本根目录仅交接指针，不从旧源码发布。

### 2026-10-15 — `.6` 三站部署完成（最新共享指针）

- 文档收尾 `3b0145c8abbf57d581f99084e88118ea7e759e3f` 已原子推送至发布分支与 `custom/integration`，两远端 ref 核验一致；15 份仓库文档及本目录两个共享入口同步。仅文档提交，运行标签及镜像不变。

- 运行 `655a16868` / `custom-0.2.16.6` / digest `sha256:cb074f11766d9190f4e5f3479a0750c7a759a562bfc142aa3067a0d4bfbfc42e` 已发布；17:49–17:51 顺序更新主站、L1、COS，17:54 复核健康、重启 0、关键日志 0。主站等待请求归零后重建，未强制中断。
- 本地最终镜像权限/WebSocket/重启验收通过，三站 PostgreSQL、配置/数据/OpenResty 备份校验通过。只重建应用，不改数据库、Redis、卷、网络、反代或历史账目；备份与 `.5` 回滚镜像保留。
- 模块化、取消结算恢复与分组切换规则已上线；新 API Key 主备分组尚未开发。共享状态、发布报告、方案/执行/复核、性能/账务/WS、升级问题/维护说明均以活动工作树最新文件为准，不掩盖 Actions 与原验收限制。
- 完整发布/回滚记录：`C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_RELEASE_0_2_16_CUSTOM6_20261015.md`。本根目录源码不参与发布，不批量提交其旧改动。

### 2026-10-15 — `.6` 源码已推送，发布通道阻塞（共享指针）

- 准备提交 `d2476c39f` 已推分组规则分支；本轮模块化、取消结算和分组规则均有本地验收，尚未部署。
- 正式工作流返回 Actions disabled / HTTP 422；未重复测试、未改生产。等待确认本地 GHCR 发布方式；实际步骤和限制见活动工作树共享文档。

### 2026-10-15 — 停止 SSE 性能追查（共享指针）

- 用户接受 SSE 未决性能风险，不再以此阻塞当前工作，不追加诊断或压测。原始结果保留，不改写为性能通过；其他限制及暂缓发布不变。
- 仅同步文档，未改代码、推送或部署；详细决定见活动工作树的项目状态、功能日志和性能报告。

### 2026-10-15 — 分组规则独立容器验收通过（共享指针）

- 固定 8 请求 / 23 尝试、两次重启、跨分组暂停及恢复、配置权限和唯一账单核对均通过；只用合成上游，无真实费用。补齐真实应用 18 路由契约；应用源码未再改。
- 本次新建容器停止但数据/日志保留。精确镜像及证据见活动工作树最终门禁报告新增节；旧模块化性能门禁仍未关闭，未推送部署。

### 2026-10-15 — 自动升级脚本加固（共享指针，本地未发布）

- 活动工作树修复 workflow 的 Bash 报告、bot 身份、连续 patch merge 和异常结果标识，33 项离线契约通过。没有应用源码或生产变化，不等于真实 Actions 已恢复。
- 详细变更和证据只维护在活动工作树 `docs/CUSTOM_FEATURE_LOG.md` / `CUSTOM_MODULARIZATION_FINAL_GATES_20261015.md`；原 SSE 性能门禁及用户暂缓发布保留。

### 2026-10-15 — 分组切换规则（共享指针，本地未发布）

- 单独分支 `codex/group-failover-rules-v0.2.16`，基线 `260f3c1b6`。分组可按错误类别设置次数/窗口/暂停，用户确认触发后全分组停调；保留手动恢复、原有安全重试和计费。
- 本地开发完成，提交 `caa717338`：后端 157 顶层 / 422 含子例、前端相关 52 项、类型/构建、22 项架构负例和差异 lint 通过。未做本功能 Docker/生产验收，不关闭旧模块化性能门禁。
- 完整实现与测试只记录于活动工作树 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_FEATURE_LOG.md`、`CUSTOM_PROJECT_STATUS.md`。旧模块化限制不关闭，未推送部署。

### 2026-10-15 — 有限 DEBUG 已结束（共享指针）

- 两版各 100 次本地合成 SSE 全部成功，日志恢复；DEBUG 首字节 p95 48.869→41.849ms，未复现候选更慢但不关闭原 mixed 门禁。本轮不再加测，运行代码仍 `53fd17b5b`，未推送/部署。
- 详情只维护在活动工作树的 `docs/CUSTOM_PROJECT_STATUS.md` 和 `deploy/acceptance/MODULAR_PERFORMANCE.md`，不从本根目录旧源码发布。

### 2026-10-15 — 模块化性能及交付收尾（共享入口，本地未发布）

- 活动运行提交 `53fd17b5b`：恢复旧故障短路求值，同源微基准、受影响单测/差异 lint 与精确新镜像 11 故障通过。正常 HTTP/SSE 对照的尾延迟仍在有限诊断，不额外开发业务或重复全量测试。
- 唯一状态在 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_PROJECT_STATUS.md`；最终证据见同目录 `CUSTOM_MODULARIZATION_FINAL_GATES_20261015.md`。根目录不作为发布源码，本轮未推送、未部署，未知图片结果继续待核对。

### 2026-10-15 — 最终容器与恢复验收（共享入口，本地未发布）

- 运行候选 `57721bba9`，验收脚本与设置演练 `a44618924`；角色、生图、11 类故障以及真实中断/重复投递通过，未知任务按用户决定继续待核对。性能收尾中，不宣称已完成或已部署。
- 唯一当前快照与逐项证据仍位于活动工作树 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_PROJECT_STATUS.md`、`CUSTOM_MODULARIZATION_FINAL_GATES_20261015.md`。根目录仅同步入口，不合并旧源码或触碰其他会话改动。

### 2026-10-15 — 模块化最终验收推进（共享指针，本地未发布）

- 本地结构主体已落地；独立修复提交 `8d5dba9a4`、`3e78ebe2b`，旧测试对齐 `9831e38c6`。完整前端 3176 项及真实 PG 取消/确认丢失/冻结隔离通过，最终 Go WS、构建/恢复/性能/镜像尚未全部完成。
- 用户再次确认主任务是降低主线合并耦合；不扩展新业务。未知上游结果保留待核对、不新增管理员核对入口，暂缓发布。没有 push、标签或生产变更。
- 唯一当前状态和精确证据在活动工作树 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_PROJECT_STATUS.md`，根目录只同步入口；不将下方历史失败/完成判断当作最新结论。

### 2026-10-15 — 批量取消规则确认及本地修复（仅同步）

- 用户确认：已发出继续正常结算，取消不退款；上游明确生成失败仍不收费，未发出不收费。保留已生成图片及下载，不修改历史费用。
- 活动工作树已修复成功及迟到成功因取消被整笔退款的路径，合成用例精确验证 3 项仅 2 项已发送，实扣 0.50 / 原预留 0.75，重复取消不重复扣费；其它恢复/未知结果边界仍在验证，不能作为发布通过记录。
- 入口 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom/docs/CUSTOM_PROJECT_STATUS.md`；未推送部署，三站生产仍 `.5`，本目录其他会话修改保留。
- 本地取消修复 `55765c473`，相关定向/Go vet/真实 PostgreSQL CAS 及前端类型/lint 通过；WS 独立复现 `3856b469a` 仍失败，未知结果恢复等剩余门禁没有隐瞒为已完成。

### 2026-10-15 — 模块化复核停止项（仅同步，本地未发布）

- 活动分支 `codex/custom-modularization-v0.2.16` 已完成多项接口解耦与局部测试；P4/P6 账务验收发现普通兼容批量部分成功后取消漏结算，原基线和候选均复现。保留失败用例，未修改运行账务或生产费用。
- 此前“P0–P6 全部完成”已撤回；WS 跨轮身份、全量门禁、恢复及性能仍需闭环，按方案停止收尾，待确认独立修复范围。详细历史证据在[归档复核记录](archive/20261101/CUSTOM_MODULARIZATION_REVIEW_20261015.md)。
- 没有推送、标签或部署，生产仍 `0.2.16-custom.5`；根目录其他会话改动保留。
- 活动工作树新增本地提交 `31545ff8a`、`d596bae70`、`fa677d301`；包含刻意保留的账务失败回归用例，不是可发布候选。

### 2026-10-14 — 本地实施（未发布）— 定制模块化 P0/P1

- 用户已批准执行，不再是下方历史记录的“待审批”。活动分支 `codex/custom-modularization-v0.2.16`；P0 提交 `b3dbe92d6`。P1 增加真实路由/菜单/设置权限接入及负向架构检查，已本地通过；后续阶段仍在执行。
- 详细变更及测试以[归档执行记录](archive/20261101/CUSTOM_MODULARIZATION_EXECUTION.md)为准，根目录只同步入口。未推送、未部署、生产仍 `.5`；不覆盖其他会话源码。

### 2026-10-14 — 仅方案（planned）— 定制模块化执行方案

- 用户要求将解耦建议写成执行方案。历史入口已归档；当前入口为[持续优化方案书](CUSTOM_GATEWAY_OPTIMIZATION_PLAN_20261101.md)和[计划表](CUSTOM_GATEWAY_OPTIMIZATION_TRACKER_20261101.md)。
- 方案包含 P0 基线、P1 门禁、P2 前端/品牌、P3 后端装配、P4 生图/审计、P5 故障策略和 P6 联合验收；每阶段有操作、验收与停止条件，保持 API/数据库/权限/计费行为。
- 本轮只更新文档，阶段均待审批；没有修改运行代码、提交推送或部署，生产仍为 `.5`。其他会话未提交改动保留。推送与生产发布需后续明确授权。

### 2026-10-14 — 已部署（deployed）— 网关故障切换 `0.2.16-custom.5`

- **坐标**：活动工作树 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom`，分支 `codex/v0.2.16-image-studio`；运行提交 `00e8f24a40eba481d1e61cfebb5f4ab3f9401a2b`，标签 `custom-0.2.16.5` 已推送。验收脚本 `3fed247fa`、本地报告 `42e456012`，最终生产发布文档 `989594099` 已推送。
- **功能**：同账号 5 分钟累计 3 次 overload 默认冷却 10 分钟；额度/凭据/模型不可用及暂时性上游错误按类别有界重试与冷却，按原调度换备用；参数/安全拒绝和已输出流不重放。不改计费、原调度评分、分组权限，无新迁移，不声称所有供应商原生协议已重写。
- **验证 / 镜像**：相关 Go 单测、vet、隔离检查、Docker 构建及 11 类合成故障验收通过，无真实模型费用。镜像 `ghcr.io/hzihuan001/sub2api:0.2.16-custom.5` / `sha256:3a2f925574266819adc3cddad9595170cd71404519f315326f83d61098b6a80b`，GHCR 回拉与验收镜像一致。Actions 仍 disabled，本地门禁后直发，不算 CI 通过。
- **生产**：20:32–20:33（Asia/Shanghai）主站 ai.moshu.cloud、L1 api.moshu.cloud、COS cos.moshu.cloud app-only 顺序更新；20:34 复核 healthy、重启 0、版本/commit/digest/Compose 一致，内外健康及静态入口 200，关键启动错误 0。数据库、Redis、网络、卷和反代保持。
- **备份 / 回滚**：`/opt/sub2api-backups/v0.2.16-custom.5-20261014T120809Z` 已校验；`.4` digest `sha256:a4b7d421e233a1484c92b02780fd2a2421d4ea450fc2a184c82ac253289c045e` 保留，只退应用不还原旧库。
- **交接**：完整验收及回滚命令见活动工作树 `docs/GATEWAY_RESILIENCE_V0_2_16_5_ACCEPTANCE.md`。根目录仅同步共享文档，其他会话源码保留；下方“未发布”为之前阶段，不是现状。以后从包含 `.5` 的分支继续。

### 2026-10-14 — 本地未发布 — 跨请求 overload 临时冷却

- 活动代码位于 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom`，基于 `custom-0.2.16.4`；本根目录旧分支源码未改。
- 新增 `gateway-resilience`：OpenAI 账号滚动 5 分钟累计 3 次明确 overload，复用现有冷却设置，暂避故障账号并使用既有调度选择备用；不重放已经输出的流，不改变计费。修复纯排队心跳误算输出及 WS 配对错误重复计数，支持本实例管理员清除恢复。
- 相关服务、handler、Redis 单测、WS 定向及最终组合回归全部通过；四包 Go vet 通过，迁移/manifest检查通过。未运行发布镜像/Docker验收；完整实现、测试证据和限制见活动工作树的同名日志与状态文档。
- 尚未推送、打标签、构建发布或部署；三站生产仍为 `0.2.16-custom.4`。无数据库迁移。后续发布必须从活动工作树包含这些本地修改的基线继续，不能将旧根目录代码覆盖过去。

> 本文件是 append-only 变更账本。每次定制、官方升级、验收和发布都追加记录，
> 不覆盖旧记录。详细操作流程见 [`CUSTOM_PROJECT_STATUS.md`](CUSTOM_PROJECT_STATUS.md)。
>
> 记录从 `custom-0.1.179.1` 开始。早期代理商/分站功能属于历史阶段；自
> v0.2.8 后代理商运行时已移除，不能在后续升级中误恢复。

### 2026-10-14 — 已部署（deployed）— 取消批量额外折扣 `0.2.16-custom.4`

- **完成坐标**：工作树 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom`，分支 `codex/v0.2.16-image-studio`；标签 `custom-0.2.16.4`，运行提交 `c9f6829730c8f74bbf171e03b7e384e93e2f9ea2`，业务修复 `29945161c`。代码、标签和镜像均已推送；发布文档已提交并推送为 `dde88cd3dd05907d0c13a37258863e15b5c2d1d6`，活动工作树 clean。
- **Feature ID / 实现边界**：`image-studio`、`usage-extras`；批量提交与结算、管理员分组创建/更新/复制、生图定价界面和文案。新任务使用 `pricing_snapshot_version=2`，批量折扣固定为 1，冻结比例至少为 1；保留既有分组、用户和账号倍率，usage 基础费用与实扣金额分开记录。
- **收费规则已落实**：取消新批量任务的额外五折，继续按成功请求项结算；历史任务保持提交快照，不重算、不补扣，上游额外返回图片不加收。下方“只读诊断”条目是修复前历史，不能作为当前待确认事项。
- **数据库 / 迁移**：新增 `9000_custom_batch_image_no_discount.sql`，只规范分组的批量配置和未来默认值，不修改旧任务、历史使用记录或已扣金额。主站/L1/COS 各有 1 条迁移记录；36/12/12 个分组的折扣全部为 1、冻结比例全部至少为 1。主站 17 个旧任务的价格快照及已结算 actual 金额保持不变，L1/COS 无旧任务。
- **本地验收**：最终发布镜像的三图 `$0.03`、并发、参考图、ZIP 和单张下载检查全部通过；隔离检查只对 `.sql` 应用迁移命名与不可变规则，新增 Go 迁移测试不再误判，7 项脚本回归通过。
- **发布镜像**：`ghcr.io/hzihuan001/sub2api:0.2.16-custom.4` / `sha256:a4b7d421e233a1484c92b02780fd2a2421d4ea450fc2a184c82ac253289c045e`。Actions 仍 disabled，使用通过本地门禁的同一镜像直接发布，未将其记作 CI 成功。
- **部署站点 / 时间**：2026-10-14 15:52–15:54（Asia/Shanghai），主站 `ai.moshu.cloud`、L1 `api.moshu.cloud`、COS `cos.moshu.cloud` 完成 app-only 升级；均 healthy、重启 0，内外 `/health` 与生图工作台入口 HTTP 200，无关键错误日志。
- **备份 / 回滚**：`/opt/sub2api-backups/v0.2.16-custom.4-20261014T074350Z` 已验证 dump 目录、tar 和 SHA。保留 `.3` 镜像 `sha256:a96e2a5a52e0d7a83a9829371715359b2afcc0a02168fe8bded77b55dcfdeec3` 用于回滚；只回退应用、不恢复数据库，保留迁移后分组折扣 1 和旧任务快照。
- **共享交接**：此根工作区仅更新两份共享文档，`codex/isolation-refactor-v0.2.13` 源码和其他会话未提交改动保持原样。下次工作从含 `custom-0.2.16.4` 的活动发布分支继续；旧日志逐条保留。

### 2026-10-14 — 只读诊断 — 批量生图计价与图片数

- **状态**：发现问题，未修复/未发布/未调整生产费率或历史扣费；用户尚未确认具体批次，以下为最近生产记录与代码交叉核对。
- **已验证样本**：主站 14:57（Asia/Shanghai）`gpt-image-2`，使用记录 #190308：2 项成功，每项 1 张，基础单价 $0.03，批量折扣 0.5，结算单价 $0.015，总金额 $0.03，使用记录图片数为 2。因此该笔不是漏乘 2，而是应用了五折；一批仅写一条汇总记录。
- **原因**：`batch_image_public.go` 的价格快照对 app-managed 单图请求队列也沿用批量折扣，`batch_image_settlement.go` 按成功 item 数乘快照单价。历史默认批量折扣为 0.5；不能据此推断上游普通请求也提供折扣。
- **额外发现**：主站另一批次明细的 image_count 合计 7，而汇总/用量记为 6；代码按成功子任务计数而不是图片数。批量 usage 的 total_cost 已含折扣但 UI 又标为原始金额，展示口径也需要校正。
- **建议待确认**：应用层拆单批量默认与普通单图同价，折扣必须显式配置；统一请求张数、返回张数、收费张数与日志金额语义。上游超额返回图片不能未经确认自动追加收费；历史记录不自动补扣。定位证据来自只读事务和源码，未发起付费测试。

### 2026-10-14 — 运维清理 — 无引用旧镜像

- **范围 / 结果**：按精确镜像 ID 删除本地 Docker 15 个无容器引用的旧应用/验收镜像，以及 OVH 的 2 个旧发布镜像（`0.2.15-custom.2`、`0.2.15-custom.1`）。不使用全局 prune 或强制删除；每次删除前重新检查所有运行和停止容器的引用。
- **保留**：三站当前 `a96e2a5…`、直接回滚 `edf55576…`，以及历史显式 rollback `0390d87…`；所有容器引用镜像、宣传站、CPA、数据库/Redis、基础工具镜像均保留。没有删除容器、卷、网络、备份或构建缓存。
- **验证**：本地 16 个容器、OVH 14 个容器的镜像与运行/停止状态前后未变。三站仍 healthy、重启 0；OVH 根盘可用空间从 48,357,138,432 增至 48,699,949,056 字节，约增加 327 MiB。本地未把镜像标称大小相加当作实际回收量，也未压缩 Docker 虚拟磁盘。
- **恢复 / 记录**：已发布旧镜像可从 GHCR 按原 tag/digest 重新拉取；本地临时验收镜像需由对应源码重建，原构建产物已删除。本次仅清理及同步本地文档，没有新版本或部署；本日志尚未另行推送。

### 2026-10-14 — 共享进度同步 — 发布完成后的多会话交接

- **阅读优先级**：历史条目中的“当前”“未发布”“发布中”均指记录当时；最新生产状态以 `CUSTOM_PROJECT_STATUS.md` 和最近完成的发布条目为准，历史记录不改写。
- **完成坐标**：三站 `0.2.16-custom.3`，运行提交 `a1eb0aaac`；完整发布文档已推送为 `da654fb2c`。最新代码在 `codex/v0.2.16-image-studio` 工作树，不在根目录旧 v0.2.13 分支。
- **本次文档变化**：根目录状态表更新为真实生产快照，单列旧工作树状态、备份/回滚、验证范围和下一会话起点；明确 Actions disabled 与集成分支落后的限制。本次仅更新共享文档，没有改业务代码、生产配置、发布标签或运行镜像。
- **待后续处理**：恢复 Actions；核查其他功能会话后推进集成分支，确保包含 `.3`。不能把上述未完成项写成自动升级已恢复；本次新增交接说明为本地文档更新，未另行提交推送。

### 2026-10-14 — 已部署 — Nano Banana 模型发现热修复 `0.2.16-custom.3`

- **来源**：工作树 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom`，分支 `codex/v0.2.16-image-studio`；运行代码提交 `a1eb0aaac70cda552eb92882305e6f5241c95418`，标签 `custom-0.2.16.3`。`.2` 仅保留源码标签，未部署。
- **修复**：上游 Gemini 模型目录实际返回 OpenAI `data[].id`。后端归一化后继续应用分组白名单，前端兼容两种目录；异常条目不绕过过滤，原生空目录不回填。生成、计费、参考图和下载行为不变。
- **部署**：主站 `ai.moshu.cloud`、L1 `api.moshu.cloud`、COS `cos.moshu.cloud` 使用同一镜像 `ghcr.io/hzihuan001/sub2api:0.2.16-custom.3` / `sha256:a96e2a5a52e0d7a83a9829371715359b2afcc0a02168fe8bded77b55dcfdeec3`，均 healthy、重启 0、入口与健康检查 200。
- **验证**：受影响后端/前端测试、静态检查、生产构建和隔离 Docker 白名单允许/拒绝验证通过。主站真实分组密钥经本机、公网均返回 `gemini-nano-banana-2.1`；未提交付费生图。Actions 禁用限制仍在，发布本地已验收镜像，未声称 CI 通过。
- **备份 / 同步**：完整备份 `/opt/sub2api-backups/v0.2.16-custom.2-20261014T031705Z` 可读且校验通过；回滚 `.1` 只需重建应用，无迁移。完整发布、验证、回滚记录以最新工作树的共享文档为准；此旧树其他会话的未提交改动保持原样。

### 2026-10-13 — 升级会话交接 — v0.2.16 与生图移植

- 新候选在 `C:/Users/a/.codex/worktrees/upgrade-v0-2-16-image-studio/sub2api-custom`，分支 `codex/v0.2.16-image-studio`；从 `custom-0.2.15.3` 合并官方 v0.2.16，选择移植生图会话 14 个功能提交。
- 官方 merge `d3b78cf8c`，生图移植止于 `2c007ec6a`，运行修复 `e42db1f11`，验收脚本 `f17cae568`。前端、后端受影响回归、真实 PostgreSQL、Docker 权限与 mock 生图、同数据库旧镜像回滚验收通过；本地地址 `http://127.0.0.1:18086`。
- 详细功能、验证和限制以候选工作树的 `docs/CUSTOM_FEATURE_LOG.md`、`docs/UPGRADE_V0_2_16_ACCEPTANCE.md` 为准；发布标签 `custom-0.2.16.1` 已推送，GHCR digest `sha256:edf55576e8ea73d2a552d7489cabdd2a6f282290e2ac713cda0d5504a55f5f17` 已部署。
- 当前生产主站、L1、COS 均为 `0.2.16-custom.1`。本树旧快照和未提交公共文档/DNS 记录原样保留，不能将旧 v0.2.13 基线误当作最新版本。

### 2026-10-14 — 生产发布记录 — v0.2.16-custom.1

- 发布标签：`custom-0.2.16.1`；候选分支：`codex/v0.2.16-image-studio`。
- GHCR 镜像：`ghcr.io/hzihuan001/sub2api:0.2.16-custom.1`，digest `sha256:edf55576e8ea73d2a552d7489cabdd2a6f282290e2ac713cda0d5504a55f5f17`。
- 主站、L1、COS 均已只替换应用镜像并健康运行；三个域名 `/health` 均 200。备份标识：`/opt/sub2api-backups/v0.2.16-custom.1-20261014T0010Z`。
- 清理未使用旧 Sub2API/CPA 镜像和可回收 Buildx 缓存，保留当前及必要回滚镜像；数据库、Redis、卷、网络未删除。
- 详细验收和 Actions 暂停导致的本地 Buildx 发布说明见候选工作树的 `docs/UPGRADE_V0_2_16_ACCEPTANCE.md`。

## 当前状态（2026-10-12）

- 最近发布：`custom-0.2.13.6`，官方基线 `v0.2.13`。
- 当前生产镜像：`ghcr.io/hzihuan001/sub2api@sha256:1dc23cebaa1b8fb3d7629c0a84581c5f8f6b006268d19dff6cd5f832eef59c48`。
- 当前工作分支：`codex/isolation-refactor-v0.2.13`；同步框架 HEAD 为 `1fa5f4478`，本文档提交后的 HEAD 以 `git log` 为准。
- 长期集成基线：`origin/custom/integration`，当前为 `fd7c1b914`。
- 本文件和项目状态文档不包含服务器凭据、API Key、私钥、`.env` 或生产数据库内容。

## 当前功能清单

| Feature ID | 当前行为 | 代码/测试边界 | 迁移要求 |
| --- | --- | --- | --- |
| `operator` | operator 认证、默认拒绝的管理路由、角色权限配置、菜单和页面守卫；admin 仍保留严格超级管理员语义 | `backend/internal/authz`、`backend/internal/server/middleware`、`frontend/src/authz`、角色/权限测试 | 已有迁移保持不变；新增迁移只能使用 `9000_custom_` 前缀 |
| `prompt-audit` | `off`、`capture_only`、`async_audit`、`blocking`；捕获事件、类型筛选、详情、导出、删除和保留策略 | `backend/internal/securityaudit`、`frontend/src/features/prompt-audit`、对应后端/前端测试 | 追加式；不得修改已发布迁移 |
| `image-studio` | Moshu 生图工作台、批量任务、应用层单图拆分、队列、参考图、单张下载和 ZIP 下载；默认生图尺寸为 2K | `backend/internal/service/batch_image_*`、`frontend/src/features/image-studio`、用户工作台视图、批量测试 | 追加式；对象/任务数据需兼容旧镜像 |
| `branding` | 对客页面、公共文案和图片工作台统一使用 Moshu，避免把上游项目名暴露给用户 | `frontend/src/i18n`、品牌工具、公共页面测试 | 无独立数据迁移 |
| `usage-extras` | 管理员使用记录显示缓存命中率、分页跳转等增强；用户侧不显示管理员专属字段 | 管理员使用记录 handler/view 与前端测试 | 无破坏性迁移 |

### 2026-10-12 — 运维变更 — 下游域名迁移与 Cloudflare 代理

- **需求**：改善两个下游站点从国内网络访问时偶发无法进入和首页响应较慢的问题。
- **Feature ID**：`infrastructure`
- **官方基线**：不涉及代码版本；基于当前生产部署。
- **实现边界**：
  - `api.moshu.cloud` 指向 OVH 上的 L1 站点，`cos.moshu.cloud` 指向 OVH 上的 COS 站点；
  - OVH OpenResty 两个 vhost 增加新域名，继续复用原应用容器、端口、数据库、Redis、卷和 10 小时读写超时；
  - 为两个新域名签发 Let’s Encrypt SAN 证书，并配置自动续期部署钩子；
  - Cloudflare DNS 的 `api`、`cos` 记录均切换为 `Proxied`，旧 `tokenpulse.top` 记录保持原状作为对照；
  - 变更前备份保存在服务器的运维备份目录，未将凭据、私钥或完整生产配置写入仓库。
- **用户可见行为**：可通过 `https://api.moshu.cloud` 和 `https://cos.moshu.cloud` 访问两个下游站点，站点内容和账号数据不变。
- **数据库/迁移**：无。
- **测试**：两个新域名 HTTPS 证书校验通过；`/health` 均返回 HTTP 200；容器均为 healthy；服务器本机应用健康检查约 1 ms。开启 Cloudflare 代理后，测试网络下载首页约 3.5–4.7 秒；切换前直连 OVH 的同类测试曾超过 25 秒未完成，说明主要瓶颈在外部传输链路而非应用容器。
- **提交/PR**：仅文档追加，未产生代码提交。
- **发布镜像**：无。
- **部署站点**：OVH；两个站点的 DNS、证书和 OpenResty 配置已生效，健康检查通过。
- **回滚**：恢复 DNS 为 DNS-only、恢复变更前 vhost 与证书备份即可；应用数据库和容器无需回滚。
- **备注**：继续观察不同地区访问速度、SSE/API 长连接和 Cloudflare 5xx。若出现长请求中断，优先检查 Cloudflare 代理对长连接的限制与 SSE 心跳，再调整边缘规则；不要仅通过延长源站超时处理。

## 版本与功能时间线

### 2026-10-04 — 同步隔离和升级自动化加固

- **需求/目的**：让官方下一次发布可以自动生成升级分支、冲突报告和测试结果，避免再次从历史大合并提交中人工猜测定制内容。
- **实现**：
  - 以 `custom/integration` 作为长期集成基线；
  - 上游 merge 单独提交，定制补丁逐个提交；
  - 自动生成 `upgrade/upstream-vX.Y.Z` 草稿 PR；
  - 固定 Go、Node、pnpm；默认只读权限；显式处理 fetch/merge/检查失败；
  - 增加 range-diff、生成代码、迁移、feature manifest 和受保护路径检查；
  - 通过 `custom/manifest.yml` 与 `.github/custom-features.json` 维护稳定 feature ID。
- **关键提交**：`c72ec17e2`、`6f04e714e`、`7eac4e915`、`0771ce2eb`、`dcce7b44c`、`8f8e58825`、`3360bd4d9`、`1fa5f4478`。
- **验证**：主线同步工作流成功运行；最新 CI 和 Security Scan 通过；升级工作流不负责构建、发布或部署。
- **发布**：未产生新的生产镜像；生产继续使用 `custom-0.2.13.6` 对应 digest。
- **后续**：`patch_branches` 暂为空，不能把旧历史分支直接加入自动补丁栈。

### 2026-10-04 — `custom-0.2.13.6`

- **官方基线**：`v0.2.13` / `3040209f2`。
- **功能**：完成 v0.2.13 定制发布后的隔离验收资料整理、合规文案品牌修复和发布坐标固定。
- **保留**：operator、Prompt Audit、Moshu 生图工作台、批量生图、使用记录增强和对客品牌。
- **验证**：本地三站 Docker 验收、批量生图 fan-out、参考图、单张下载、ZIP 下载和关键质量门禁通过。
- **回滚**：保留上一版镜像和数据库/配置备份；生产回滚只恢复应用镜像，除非官方迁移不可逆。

### `custom-0.2.13.1` 至 `custom-0.2.13.5`

- 合并官方 v0.2.13 并保留 GPT 图片引用、工作台批量任务和既有定制功能。
- 完成应用管理的批量单图请求、参考图处理、下载和本地 Docker 验收记录。
- 这些版本的验收报告是历史证据；不能把旧报告当作当前 `.6` 的新生产验收结果。

### `custom-0.2.11.10`

- 完成批量生图工作台下载体验和 ZIP 归档改造。
- 保留单张下载、批量下载、任务状态和失败项信息。

### `custom-0.2.8.x`

- 扩展角色权限和对客品牌；移除代理商运行时功能，保留 operator、审计、生图等当前定制层。
- 之后的升级不得因为旧代理商分支或旧生产镜像而恢复已移除的代理协议、产品同步或结算代码。

### `custom-0.2.5.x`（历史代理阶段）

- 曾实现代理商协议、产品/账号同步、DeepSeek/Kimi 兼容、定价快照与结算对账等能力。
- 这些改动已标记为历史，不属于当前运行时；只用于解释旧标签和旧数据库/日志，不作为新升级的合并目标。

### `custom-0.2.0.2`

- 角色权限管理升级为可配置策略，扩展 operator 菜单与内容控制。

### `custom-0.1.183.x`

- 增加管理员使用记录的缓存命中率和分页增强。
- 增加 Prompt Audit 的 `capture_only`、筛选、导出、保留和排除用户能力。
- 增加 Moshu 生图工作台、参考图和尺寸/下载相关能力。

### `custom-0.1.179.1`

- 初始 Operator 权限定制：固定允许/拒绝管理接口，普通用户与管理角色认证边界分离。

## 每次新定制必须追加的记录模板

复制下面模板追加到本文件顶部（不要修改历史条目）：

```markdown
### YYYY-MM-DD — <版本或“未发布”> — <简短标题>

- **需求**：
- **Feature ID**：`operator` / `prompt-audit` / `image-studio` / `branding` / `usage-extras` / 新 ID
- **官方基线**：官方 tag、commit；若是定制迭代，注明基于哪个 custom tag
- **实现边界**：列出新增/修改文件夹、API、页面和配置；不要把整仓库写成影响范围
- **用户可见行为**：
- **数据库/迁移**：无；或列出新增迁移文件（必须是 `9000_custom_<name>.sql`）
- **测试**：单元、集成、前端、Docker 验收的明确结果
- **提交/PR**：commit、PR URL；若未推送写“仅本地”
- **发布镜像**：tag、immutable digest；未发布写“无”
- **部署站点**：主站/测试站/未部署；记录健康检查结果
- **回滚**：旧镜像、是否需要数据库恢复、是否有不可逆迁移
- **备注**：兼容性、已知限制、后续工作
```

## 每次官方升级必须追加的记录模板

```markdown
### YYYY-MM-DD — upstream <vX.Y.Z>

- **上游**：tag、commit、自动升级 PR URL
- **基线**：`custom/integration` commit
- **冲突**：无；或列出文件、原因和处理方式
- **检查**：range-diff、生成代码、迁移、后端、前端、Compose、Docker 验收
- **定制保留**：列出本次确认过的 feature ID
- **发布决定**：阻塞 / 仅合并未发布 / 已创建 custom tag
- **镜像**：tag 与 digest；未构建写“无”
- **部署**：站点、时间、健康结果；未部署写“无”
- **回滚证据**：旧 digest、备份位置（只写非敏感标识）
```

## 多会话记录规则

- 功能会话负责记录自己实际完成的代码、测试和边界；不要让版本更新会话替代填写功能日志。
- 版本更新会话负责记录官方 tag、冲突、合并、镜像 digest、部署和回滚；不要把未验收的功能写成“已发布”。
- 同一 feature 同时被多个会话修改时，先在 `CUSTOM_PROJECT_STATUS.md` 标明负责人、分支和阻塞关系；合并后再追加一条完整日志。
- 失败的升级、回滚或验收也要记录，但要明确标记为“失败/阻塞/未部署”，不能删除失败历史。
- 日志引用 commit、PR、镜像 digest 和测试结果即可，不引用密码、Token、私钥、真实提示词或完整生产配置。
- 日志和 PR 不得出现 JWT/TOTP、完整 Authorization/Header、可直接登录的 SSH 命令或数据库内容；测试凭据只放本地秘密配置。

### 2026-12-14 — 0.2.29-custom.4 候选 — 独立视频平台与 Seedance 适配器

- **需求**：为 Seedance 视频生成提供独立账号平台，后续可接入 Wan、MiniMax 等供应商，避免继续把视频账号与 OpenAI 文本账号混用。
- **Feature ID**：`video-platform`（当前实现以平台/供应商注册表为边界，后续可拆为独立插件包）。
- **官方基线**：基于 `custom-0.2.29.3`，当前集成提交为 `d4c87c1f9`。
- **实现边界**：新增 `video` 平台目录和管理端账号入口，凭据增加 `video_provider` / `video_protocol`，Seedance 支持 OpenAI 视频协议与 Ark 协议；视频任务创建、状态、删除、内容重定向、Composite 任务归属和一次性完成计费共用异步任务边界。视频成品只转发上游重定向，不进入 VPS 字节流。分组支持视频能力和定价字段。Wan、MiniMax、native 协议仅登记为预留项并 fail-closed。
- **用户可见行为**：管理员可在「视频生成」平台创建 Seedance API Key 账号，选择协议并加入视频分组；视频组仍可配置按次或现有视频价格规则。客户端继续使用统一 `/v1/videos` 接口或 Ark 路径。
- **数据库/迁移**：无新增迁移，平台和供应商字段保存在已有账号凭据 JSON 中。
- **测试**：完整 Go `go test ./... -count=1` 通过，`go build ./cmd/server` 通过；前端账号/分组定向测试 187/187 通过，`pnpm run typecheck`、`pnpm run build` 和 i18n 检查通过。仅有既有 Browserslist 与 chunk size 警告。
- **提交/PR**：本地集成分支提交 `3070e6c0d`、`e97504522`、`d9c485f8d`、`d4c87c1f9`、`24d968370`、`ba40dca3f`、`c11b0be6d`、`9ce61f6e4`、`35b4e8d95`，尚未推送，无 PR。
- **发布镜像**：无，尚未部署。
- **部署站点**：未部署。当前主站和 L1 仍为 `0.2.29-custom.3`，COS 继续停用。
- **回滚**：部署前必须从健康 `.3` 运行状态创建新的主站/L1 时间戳 checkpoint。普通回滚只重建应用容器并保留数据库、Redis、数据卷、OpenResty 和推理入口，不恢复旧数据库。
- **备注**：只有上游提供客户端可访问的签名下载地址时，视频字节才可完全绕过 VPS。后续新增供应商只需实现 provider adapter、协议字段解析、模型目录和定价规则。

