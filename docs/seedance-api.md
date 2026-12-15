# Seedance 视频 API

支持火山方舟 Ark 的异步视频任务协议，以及 OpenAI 兼容的异步视频任务协议。两种协议共用账号绑定、状态查询和延迟计费机制。

## OpenAI 兼容视频协议

OpenAI API Key 账号可以直接转发以下端点：

- `POST /v1/videos` 和兼容别名 `POST /v1/videos/generations` 创建任务。
- `GET /v1/videos/{id}` 或 `GET /v1/videos/generations/{id}` 查询状态，支持上游返回的 `id` 或 `task_id`。
- `GET /v1/videos/{id}/content` 或 `GET /v1/videos/generations/{id}/content` 获取成品跳转。自 `0.2.29-custom.6` 起，网关 将上游指向 `https://vod.llmroute.cc/` 的 301、302、303、307、308 统一返回为指向 `https://vod.moshu.cloud/` 的空体 307。缺失或无效的跳转、直接返回的视频正文均无法作为成品交付。

请求体会原样转发，仅按账号的模型映射改写 `model`。支持 `prompt`、`duration`/`seconds`、`resolution`、`ratio`/`aspect_ratio`、`size`、`images`、`start_frame`、`end_frame`、`reference_videos` 和 `reference_audios` 等字段。视频和音频参考素材不会被当作图片审计素材。

创建响应和状态响应中的视频 URL 会递归检查。只有精确匹配 `vod.llmroute.cc` 的 URL 才会改写，路径中携带的签名不会被重新解析或重建。

新账号建议用[独立视频平台](video-platform.md)的 Seedance 适配器和 OpenAI 视频协议。万模文档要求通过公网 HTTPS 直链提交素材。需要参考音频或参考视频时选 `seedance-2.5-720p`。签名成品链接按上游文档默认有效 24 小时，实际以 `expires_at` 为准。使用第一段成品续作时，直接把仍然有效的链接放入 `reference_videos`，无需中转站下载。

已有 OpenAI 兼容账号可按以下步骤配置。

1. 创建 OpenAI 平台的 **API Key** 账号，Base URL 填写上游根地址，例如 `https://direct-api.llmroute.cc`，不要把密钥写入代码或文档。
2. 在账号端点能力中勾选 **Seedance 视频（Ark / OpenAI）**。该能力只对 OpenAI API Key 账号和非空自定义 Base URL 生效。
3. 将账号加入 OpenAI 分组并启用分组的图片/视频生成权限。配置公开模型到上游模型的映射，例如 `seedance-2.0-720p` 和 `seedance-2.5-720p`。
4. 在渠道或分组计费目录中配置模型价格。固定单条价格使用按次模式，需要按时长计费时使用视频模式；创建请求不会立即扣费。

查询状态为 `completed` 或 `succeeded` 且存在顶层 `url`、`video_url`、`download_url` 或已识别的结果字段（例如 `video.url`、`content.video_url`）时结算。`/content` 成功返回可用跳转也视为成品已就绪。参考素材、缩略图、失败、取消、过期和排队中的任务不触发计费。状态轮询与内容请求共用一次性结算声明，避免重复扣费。任务始终绑定创建时的账号。

示例：

```bash
curl "$SUB2API_BASE_URL/v1/videos" \
  -H "Authorization: Bearer $SUB2API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "seedance-2.0-720p",
    "prompt": "雨夜街道，镜头缓慢推进",
    "duration": 15,
    "ratio": "16:9",
    "resolution": "720p"
  }'

curl "$SUB2API_BASE_URL/v1/videos/$VIDEO_ID" \
  -H "Authorization: Bearer $SUB2API_KEY"

curl -i "$SUB2API_BASE_URL/v1/videos/$VIDEO_ID/content" \
  -H "Authorization: Bearer $SUB2API_KEY"
```

Ark 原生接口仍保持如下行为，无需把 `content[]` 转换成 OpenAI `messages` 或 Grok `prompt`。

## 配置

1. 创建 OpenAI 平台的 **API Key** 账号，填写 Ark API Key，Base URL 使用 `https://ark.cn-beijing.volces.com/api/v3`。兼容服务可填写自己的 `/api/v3` 或 `/v3` Base URL。
2. 在账号的端点能力中勾选 **Seedance 视频（Ark / OpenAI）**。默认不启用，避免请求误调度到其他 OpenAI 账号。支持创建、编辑与批量编辑。
3. 将账号加入 OpenAI 分组并启用分组的「允许图片生成」媒体权限；合成分组也可路由到这些账号。
4. 配置模型映射，例如将公开模型名 `seedance-video` 映射到实际 `doubao-seedance-*` 模型或 `ep-*` 推理接入点。配置对应模型的输出 token 价格；本接口不使用 Grok 的按秒视频价格。

## 调用

```bash
curl "$SUB2API_BASE_URL/api/v3/contents/generations/tasks" \
  -H "Authorization: Bearer $SUB2API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "seedance-video",
    "content": [{"type": "text", "text": "海浪轻轻拍打沙滩"}],
    "duration": 5,
    "resolution": "720p",
    "ratio": "16:9",
    "generate_audio": true
  }'

# 使用创建响应中的原生 id 查询，直至 succeeded / failed / cancelled 等终态。
curl "$SUB2API_BASE_URL/api/v3/contents/generations/tasks/$TASK_ID" \
  -H "Authorization: Bearer $SUB2API_KEY"

curl -X DELETE "$SUB2API_BASE_URL/api/v3/contents/generations/tasks/$TASK_ID" \
  -H "Authorization: Bearer $SUB2API_KEY"
```

亦支持 `/v3`、`/v1` 和无版本前缀别名。Ark SDK 的 Base URL 可改为 `$SUB2API_BASE_URL/api/v3`。文本、图片、视频、音频内容、角色及扩展参数原样传递，仅按账号配置改写请求中的模型名。响应保留原生结构，匹配万模视频域名的链接按上文规则改写。

## 任务与计费

- 查询和删除只能访问同一用户、同一 API Key、同一分组创建的任务，并始终使用原提交账号；不会转到其他账号查询。
- 创建时不扣 token 用量。首次查询到 `succeeded` 后，根据上游 `usage.completion_tokens` 计费；重复查询由共享缓存声明和持久化用量去重共同保护。失败、排队及运行中的任务不计费。
- Redis 保存任务绑定及创建时的模型快照，默认 24 小时。需保留 Redis 状态并在有效期内查询完成结果。当前不会后台轮询；只使用回调而不查询的任务不会自动结算。
- 不开放上游的任务列表接口，防止共享账号的任务泄露给其他用户。删除遵循上游语义，不自动退款。
- 异步创建的上游错误不自动重试，以免重复创建付费任务。

协议依据：[火山官方 Go SDK](https://github.com/volcengine/volcengine-go-sdk/blob/master/service/arkruntime/model/content_generation.go)、[创建任务文档](https://www.volcengine.com/docs/82379/1520757)、[查询任务文档](https://www.volcengine.com/docs/82379/1521309)。
