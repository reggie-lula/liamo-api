# `/s1/video/generations` 接口调用文档

## 概述

`/s1/video/generations` 使用火山方舟 Seedance 的请求格式。Seedance 2.5、2.6 及其 Flash 版本均可通过此接口生成、编辑和延长视频。`POST /doubao/api/v3/contents/generations/tasks` 使用同一套参数。

**完整路径：** `POST /s1/video/generations`
**轮询路径：** `GET /s1/video/generations/:task_id`
**取消/删除路径：** `DELETE /s1/video/generations/:task_id`

---

## 认证

```
Authorization: Bearer sk-your-api-key
Content-Type: application/json
```

---

## 提交任务 — `POST /s1/video/generations`

### 请求体

```json
{
  "model": "doubao-seedance-2-0-260128",
  "content": [
    {
      "type": "text",
      "text": "一只猫在草地上奔跑"
    },
    {
      "type": "image_url",
      "image_url": {
        "url": "https://example.com/cat.jpg"
      },
      "role": "first_frame"
    }
  ],
  "resolution": "720p",
  "ratio": "16:9",
  "duration": 5,
  "generate_audio": true,
  "seed": 42
}
```

### 字段说明

#### 顶层字段

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `model` | string | **是** | 模型名称 |
| `content` | ContentItem[] | **是** | 非空多模态内容数组。编辑时请在文本中明确描述要修改的内容 |
| `omni_reference_task_type` | string | 否 | 2.5 和 2.6 系列支持 `auto`（默认）、`reference`（参考生成）、`edit`（编辑）、`extend`（延长） |
| `resolution` | string | 否 | 2.5 和 2.6 系列默认 `720p`。各版本支持的分辨率见下表 |
| `ratio` | string | 否 | 画面比例，如 `16:9`。编辑和延长仅支持 `adaptive` |
| `duration` | int | 否 | 2.5 和 2.6 系列支持 4–30 整秒或 `-1`（自动）。编辑仅支持 `-1` |
| `output_format` | string | 否 | 2.5 和 2.6 系列支持 `mp4`（默认）和 `mov` |
| `seed` | int | 否 | 随机种子，用于结果可复现 |
| `generate_audio` | bool | 否 | 是否生成音频 |
| `return_last_frame` | bool | 否 | 是否返回最后一帧 |
| `service_tier` | string | 否 | 服务级别（如 `default`/`flex`） |
| `execution_expires_after` | int | 否 | 执行超时（秒） |
| `draft` | bool | 否 | 草稿模式 |
| `watermark` | bool | 否 | 是否添加水印 |
| `camera_fixed` | bool | 否 | 是否固定机位 |
| `callback_url` | string | 否 | 异步回调 URL |
| `safety_identifier` | string | 否 | 安全标识符（用于滥用举报） |
| `tools` | array | 否 | 工具列表，如 `[{"type": "web_search"}]` |
| `metadata` | object/string | 否 | 任意元数据 |

#### ContentItem 结构

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `type` | string | **是** | 类型：`text`、`image_url`、`video_url`、`audio_url`、`draft_task` |
| `text` | string | 条件 | `type=text` 时必填，提示词内容 |
| `image_url` | `{url: string}` | 条件 | `type=image_url` 时使用，图片 URL |
| `video_url` | `{url: string}` | 条件 | `type=video_url` 时使用，填写公网视频地址或 `asset://<ASSET_ID>` |
| `audio_url` | `{url: string}` | 条件 | `type=audio_url` 时使用，音频 URL |
| `draft_task` | `{id: string}` | 条件 | `type=draft_task` 时使用，草稿任务 ID |
| `role` | string | 否 | 角色提示：`first_frame`、`last_frame`、`reference_video` 等 |

### 视频编辑

在 `content` 中提供至少一个带 `role: "reference_video"` 的视频。用 `@video1`、`@video2` 指明要修改的素材，并在提示词中写清替换、删除或增加的内容。以下请求中的视频地址需换成实际素材地址。

```json
{
  "model": "doubao-seedance-2-6-261215",
  "omni_reference_task_type": "edit",
  "content": [
    {"type": "text", "text": "把 @video1 中的白色雨伞替换成红色，保持镜头运动和其他物体不变。"},
    {
      "type": "video_url",
      "role": "reference_video",
      "video_url": {"url": "https://example.com/street.mp4"}
    }
  ],
  "resolution": "720p",
  "ratio": "adaptive",
  "duration": -1
}
```

- 显式指定 `edit` 时，省略 `ratio` 或 `duration` 会自动补为 `adaptive` 和 `-1`。传入固定比例或固定时长会在提交前返回 HTTP 400。指定 `extend` 时也需自适应比例，可以指定输出秒数。
- 待编辑视频需为 4–30 秒。全部输入视频合计不超过 30 秒，标准版最多 10 段，Flash 最多 5 段。网关检查参数和数量，方舟检查实际素材时长及提示词意图。详见[方舟视频生成 API](https://docs.volcengine.com/docs/ark/create-video-generation-task-api?lang=zh)。
- 使用 `/v1/videos` 或 `/v1/responses` 时，将提示词放在 `prompt` 或 `input`，把参考视频数组放在 `metadata.content`，并设置 `metadata.omni_reference_task_type` 为 `edit`。
- 旧版 `/v1/video/generations` 使用 `prompt` 和上述 `metadata`。编辑时请省略 `seconds`、`duration` 和 `metadata.duration`，让插件自动填入 `-1`。旧版入口的通用校验会拒绝显式负数。

### 支持模型

| 模型 ID | 说明 |
|---------|------|
| `doubao-seedance-1-0-pro-250528` | Seedance 1.0 Pro |
| `doubao-seedance-1-0-lite-t2v` | Seedance 1.0 Lite (文生视频) |
| `doubao-seedance-1-0-lite-i2v` | Seedance 1.0 Lite (图生视频) |
| `doubao-seedance-1-5-pro-251215` | Seedance 1.5 Pro |
| `doubao-seedance-2-0-260128` | Seedance 2.0 Pro |
| `doubao-seedance-2-0-fast-260128` | Seedance 2.0 Fast |
| `doubao-seedance-2-0-mini-260615` | Seedance 2.0 Mini |
| `doubao-seedance-2-5-260628` | Seedance 2.5，支持 480p、720p、1080p、4k |
| `doubao-seedance-2-5-flash-261115` | Seedance 2.5 Flash，支持 480p、720p |
| `doubao-seedance-2-6-261215` | Seedance 2.6，支持 720p、1080p、4k |
| `doubao-seedance-2-6-flash-261215` | Seedance 2.6 Flash，支持 480p、720p、1080p |

### 2.6 系列计费

下表采用[方舟刊例价](https://docs.volcengine.com/docs/ark/model-pricing?lang=zh)，单位为元 / 百万 tokens。Flash 不自动应用上游限时优惠。

| 模型 | 输出分辨率 | 含视频输入 | 不含视频输入 |
|------|------------|-----------:|-------------:|
| 2.6 | 720p | 42 | 70 |
| 2.6 | 1080p | 46 | 77 |
| 2.6 | 4k | 19 | 31 |
| 2.6 Flash | 480p | 19 | 31 |
| 2.6 Flash | 720p | 17 | 28 |
| 2.6 Flash | 1080p | 15 | 25 |

2.5 和 2.6 系列按输出秒数预估用量，自动时长按 30 秒预估。预扣时不读取远程素材时长。视频编辑使用含视频输入单价，成功后按上游 `usage.completion_tokens` 多退少补，缺失时回退到 `usage.total_tokens`。

### 响应

使用内置插件时，用返回的 `id` 查询任务。其他字段取决于上游响应。

```json
{
  "id": "task_7f3a9b2c1d4e5f6a"
}
```

---

## 查询任务 — `GET /s1/video/generations/:task_id`

### 请求

```
GET /s1/video/generations/task_7f3a9b2c1d4e5f6a
Authorization: Bearer sk-your-api-key
```

### 查询参数

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `format` | string | 否 | 响应格式，可选值：`ni`。默认不携带时返回上游原始响应体 |

### 响应

#### 默认响应（不携带 `format` 参数）

直接透传上游（火山方舟 Seedance）原始响应体：

```json
{
  "id": "cgt-20260522152917-h694x",
  "model": "doubao-seedance-2-0-260128",
  "status": "succeeded",
  "created_at": 1779434957,
  "updated_at": 1779435066,
  "content": {
    "video_url": "https://example.com/generated_video.mp4"
  },
  "duration": 5,
  "resolution": "480p",
  "ratio": "1:1",
  "usage": {
    "completion_tokens": 48400,
    "total_tokens": 48400
  }
}
```

> 注：上游原始响应的具体字段因模型版本和上游接口可能有所差异，以上为典型示例。

#### `?format=ni` 响应

返回 new-api 任务元数据 + 上游原始响应体，用 `ni` 和 `upstream` 字段明确区分：

```json
{
  "code": "success",
  "message": "",
  "data": {
    "ni": {
      "id": 1,
      "created_at": 1779434957,
      "updated_at": 1779435070,
      "task_id": "task_7f3a9b2c1d4e5f6a",
      "platform": "54",
      "user_id": 1,
      "group": "default",
      "channel_id": 1,
      "quota": 1104000,
      "action": "generate",
      "status": "SUCCESS",
      "fail_reason": "",
      "result_url": "https://example.com/generated_video.mp4",
      "submit_time": 1779434957,
      "start_time": 1779434958,
      "finish_time": 1779435070,
      "progress": "100%",
      "properties": {
        "upstream_model_name": "doubao-seedance-2-0-260128",
        "origin_model_name": "doubao-seedance-2-0-260128"
      }
    },
    "upstream": {
      "id": "cgt-20260522152917-h694x",
      "model": "doubao-seedance-2-0-260128",
      "status": "succeeded",
      "created_at": 1779434957,
      "updated_at": 1779435066,
      "content": {
        "video_url": "https://example.com/generated_video.mp4"
      },
      "duration": 5,
      "resolution": "480p",
      "ratio": "1:1",
      "usage": {
        "completion_tokens": 48400,
        "total_tokens": 48400
      }
    }
  }
}
```

#### `ni` 字段说明（new-api 任务元数据）

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | int | new-api 内部任务 ID |
| `task_id` | string | 任务唯一标识 |
| `user_id` | int | 发起任务的用户 ID |
| `channel_id` | int | 使用的渠道 ID |
| `group` | string | 用户所属分组 |
| `quota` | int | 预扣费的 quota 数量 |
| `status` | string | 任务状态：`PENDING`、`SUCCESS`、`FAILURE` |
| `fail_reason` | string | 失败原因（仅失败时） |
| `result_url` | string | 结果 URL（仅成功时） |
| `progress` | string | 进度百分比，如 `"100%"` |
| `submit_time` | int | 提交时间戳 |
| `start_time` | int | 开始处理时间戳 |
| `finish_time` | int | 完成时间戳 |
| `properties` | object | 附加属性，包含上游模型名等信息 |

#### `upstream` 字段说明

上游（火山方舟 Seedance）原始响应体，字段以实际上游接口为准。

### 状态枚举

| 状态 | 说明 |
|------|------|
| `queued` | 任务排队中 |
| `in_progress` | 处理中 |
| `completed` | 已完成 |
| `failed` | 失败 |

---

## 完整调用示例

### 示例 1：图生视频（单图参考）

```bash
curl -X POST http://localhost:3000/s1/video/generations \
  -H "Authorization: Bearer sk-xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "doubao-seedance-2-0-260128",
    "content": [
      {
        "type": "text",
        "text": "让画面动起来，微风拂过，树叶轻轻摇曳"
      },
      {
        "type": "image_url",
        "image_url": {
          "url": "https://example.com/landscape.jpg"
        },
        "role": "first_frame"
      }
    ],
    "resolution": "1080p",
    "ratio": "16:9",
    "duration": 5
  }'
```

### 示例 2：视频参考生成（多图 + 参考视频）

```bash
curl -X POST http://localhost:3000/s1/video/generations \
  -H "Authorization: Bearer sk-xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "doubao-seedance-2-0-260128",
    "content": [
      {
        "type": "text",
        "text": "风格转换，将参考视频转换为赛博朋克风格"
      },
      {
        "type": "image_url",
        "image_url": {
          "url": "https://example.com/style_ref.jpg"
        },
        "role": "reference"
      },
      {
        "type": "video_url",
        "video_url": {
          "url": "https://example.com/motion_ref.mp4"
        },
        "role": "reference_video"
      }
    ],
    "resolution": "720p",
    "duration": 10,
    "generate_audio": true,
    "seed": 12345
  }'
```

### 示例 3：轮询任务状态（默认返回上游原始响应）

```bash
curl -X GET http://localhost:3000/s1/video/generations/task_7f3a9b2c1d4e5f6a \
  -H "Authorization: Bearer sk-xxx"
```

### 示例 4：轮询任务状态（返回 new-api 任务元数据 + 上游原始响应）

```bash
curl -X GET 'http://localhost:3000/s1/video/generations/task_7f3a9b2c1d4e5f6a?format=ni' \
  -H "Authorization: Bearer sk-xxx"
```

---

## 取消/删除任务 — `DELETE /s1/video/generations/:task_id`

### 请求

```
DELETE /s1/video/generations/task_7f3a9b2c1d4e5f6a
Authorization: Bearer sk-your-api-key
```

### 说明

取消排队中的视频生成任务，或者删除视频生成任务记录。

| 当前任务状态 | 是否支持 | 操作含义 | 操作后状态 |
|-------------|---------|---------|-----------|
| `queued` | 是 | 取消排队，状态变更为 `CANCELLED`，退还已扣 quota | `CANCELLED` |
| `in_progress` (running) | 否 | 不支持取消正在处理的任务 | - |
| `succeeded` | 是 | 删除任务记录，后续不支持查询 | - |
| `failed` | 是 | 删除任务记录，后续不支持查询 | - |
| `cancelled` | 否 | 已取消，不支持重复操作 | - |
| `expired` | 是 | 删除任务记录，后续不支持查询 | - |

### 响应

**成功：**

```json
{
  "code": "success",
  "message": "",
  "data": null
}
```

**失败示例（任务正在处理）：**

```json
{
  "error": {
    "code": "task_running_cannot_cancel",
    "message": "任务正在处理中，无法取消",
    "type": "new_api_error"
  }
}
```

### 示例 5：取消排队中的任务

```bash
curl -X DELETE http://localhost:3000/s1/video/generations/task_queued_id \
  -H "Authorization: Bearer sk-xxx"
```

---

## 注意事项

1. **素材地址** — 使用火山方舟能访问的公网地址或当前账号有权限使用的素材 ID。
2. **编辑提示词** — 明确指明要编辑的视频和需要修改的内容，避免上游判定的任务类型与指定类型不符。
3. **角色字段 `role`** — 用于告诉模型该素材的用途（如 `first_frame` 作为首帧、`reference_video` 作为参考视频），不影响必填校验
4. **异步任务** — 提交后立即返回 `queued` 状态，需通过 `GET /s1/video/generations/:task_id` 轮询结果
5. **查询响应格式** — 默认返回上游原始响应体；携带 `?format=ni` 参数时，返回 new-api 任务元数据（`data.ni`）和上游原始响应（`data.upstream`），两者明确区分
