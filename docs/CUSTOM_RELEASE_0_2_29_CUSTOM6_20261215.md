# 2026-12-15 视频直链候选版 0.2.29-custom.6

**生产尚未切换。** 主站和 L1 均运行 `0.2.29-custom.5`，复核时两个应用容器均为 healthy，重启计数均为 0。COS 继续停用。本次只改应用，无数据库迁移。

| 项目 | 生产及回滚基线 | 候选版本 |
| --- | --- | --- |
| 版本 | `0.2.29-custom.5` | `0.2.29-custom.6` |
| 运行代码 | `c2791a94967bc252b811dad37e289d3b493bd0e3` | `89dd8a9c521896bd285dae380cc4179dd793ca7a` |
| 镜像摘要 | `sha256:f5aa8346c05fc3766062690f1cfd67373f0900efd12bb624444a6d0cdc748d94` | `sha256:a0126815bfb998a993cd1b194d803d4207f2cc497d9ba37f67a9c1b8e9448d07` |

候选镜像已发布至 `ghcr.io/hzihuan001/sub2api:custom-0.2.29.6-rc-89dd8a9c5`。本地构建、GHCR 和按摘要拉回后的运行镜像摘要一致。本地使用 BuildKit 构建，未运行云端 CI。

## 交付与计费

- 创建任务和查询状态时，主站将视频结果 URL 的 `https://vod.llmroute.cc/` 前缀改为 `https://vod.moshu.cloud/`。路径、签名和查询参数保持原样。L1 处理已改写的链接时保持原样。
- `/v1/videos/{id}/content` 和 `/v1/videos/generations/{id}/content` 不跟随上游跳转。命中上述视频域名的 301、302、303、307、308 统一返回空体 307，并设置 `Cache-Control: private, no-store` 和 `Referrer-Policy: no-referrer`。客户端直接向边缘节点取视频，鉴权头只发往 API 站点。
- 原生 Grok 仍可使用受信任的 xAI 签名直链。网关及管理端预览不再转发 MP4 正文。只支持二进制下载的旧上游需要改为支持客户端直链。其他域名不会自动替换为自有域名。
- 万模 OpenAI 视频任务由状态查询或内容跳转首次证明完成后结算。两种先后顺序均只记一笔。仅创建任务而从不查询或请求内容，不会触发结算。未接入后台主动结算。
- [视频平台说明](video-platform.md)与[Seedance API](seedance-api.md)列出了素材要求、账号设置及签名链接有效期。

## 验收记录

- 后端四个包 166 项定向测试通过。另跑 `service`、`handler`、`server/routes` 三个包完整单元测试通过。Gin 测试使用模拟上游和内存计价仓库，覆盖跨 Key 隔离、先查状态或先取内容、重复查询、签名保持和空体跳转。
- 前端生产构建及 4 项 i18n 测试通过。构建保留既有 Browserslist 和大分包提示。Linux amd64 后端编译和 Docker 构建通过。
- 隔离环境使用独立的 PostgreSQL 和 Redis，应用内版本、提交及 PostgreSQL 18.6 客户端核验通过。本地镜像及按摘要拉回的镜像均通过 12 项 HTTP 检查。健康、首页、API 文档和公开设置返回 200。模型目录、三条创建路由、两条状态路由和两条内容路由均对匿名请求返回 401。另验前端入口脚本返回 200。已清理本次隔离环境。
- Cloudflare Worker `vod-proxy` 已绑定 `vod.moshu.cloud`。根路径返回预期的 404，OPTIONS 返回 204 并声明支持 Range。原 DNS 为 `CNAME vod → free.cdn.jindunwaf.com`。应用回滚不会更改 DNS 或 Worker。
- 尚未用真实有效的签名链接验证播放、206 分段响应或成片带宽。上游要求免登录 HTTPS 素材链接，当前 Worker 只交付成片。本地三张图片及音频尚未通过该流程生成付费成片。

## 生产回滚

备份目录为 `/opt/sub2api-backups/rollback-baseline-0.2.29-custom.5-20261215T130909Z`。已核验镜像、Compose、环境文件、应用数据和 OpenResty 归档、校验和及脚本语法。两个数据库逻辑备份均通过目录和全量解析检查，主站和 L1 迁移记录分别为 345 和 354 条。两个站点的回滚脚本通过只读检查，未执行实际回滚。

在 VPS 上运行只读检查，确认通过后按需恢复应用。旧的 `.3` 脚本不能恢复本次基线。

```bash
B=/opt/sub2api-backups/rollback-baseline-0.2.29-custom.5-20261215T130909Z
bash "$B/rollback/verify-only.sh"
```

恢复主站，脚本等待容器和本机健康检查通过。再确认公网健康。

```bash
bash "$B/rollback/rollback-main.sh" && curl -fsS https://ai.moshu.cloud/health
```

若 L1 也已更新且需要回滚，主站恢复正常后再执行下列命令。

```bash
bash "$B/rollback/rollback-l1.sh" && curl -fsS https://api.tokenpulse.top/health
```

普通回滚只恢复应用镜像。保留实时数据库、Redis、环境文件、数据卷和 OpenResty。Compose 发生镜像以外的变化时脚本会停止，需先核对差异。应用重建及启动需要时间。

## 待确认的部署顺序

1. 先发送回滚命令和新旧摘要，收到站长对本次发布的明确确认后复核生产基线、备份与候选镜像。全程保持推理入口开放，不设置维护响应或暂停路由。
2. 先更新主站应用，核对镜像、健康状态、首页、API 文档、匿名鉴权和业务请求。主站异常时停止后续更新，按需回滚。
3. 主站通过后再更新 L1 应用，复核相同项目和两站转发。保留现有并发、队列、超时和全部数据服务。
4. 有可用素材链接后，用实际任务检查轮询结果域名、空体 307、无 API Key 的 HEAD 和 Range GET。核对 206、Content-Range、播放器拖动及计费去重。用第一段成片链接作为第二段的参考视频。不要记录密钥、签名直链或素材内容。
