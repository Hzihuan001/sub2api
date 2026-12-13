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

## 后续发布要求

用户明确要求绝不再通过闸门屏蔽生产。发布和回滚期间不得增加临时 503、维护响应、暂停推理路由或等价的流量阻断，也不得把活动请求归零作为更新前置条件。生产发布手册已修改，要求推理入口保持启用并保持 OpenResty 路由配置不变。
