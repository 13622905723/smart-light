# 智能灯ASR、OCR服务 API 文档

> 基础地址：`http://127.0.0.1:8000`

---

## 1. 通用约定

### 1.1 统一响应格式

所有 HTTP 接口均返回 JSON，结构如下：

```json
{
  "code": 0,
  "message": "请求成功",
  "data": {}
}
```

| 字段      | 类型     | 说明             |
| ------- | ------ | -------------- |
| code    | int    | 业务状态码，`0`=成功   |
| message | string | 提示信息           |
| data    | any    | 响应数据（具体结构见各接口） |

### 1.2 错误码

| 错误码   | 说明                     |
| ----- | ---------------------- |
| 0     | 请求成功                   |
| 4001  | 参数有误                   |
| 4002  | 无权访问（AccessToken 过期）   |
| 4003  | 请重新登录（RefreshToken 过期） |
| 5001  | 服务器内部错误                |
| 10001 | 图片文字识别失败               |
| 10002 | 图片切分失败                  |
| 20001 | 语音识别任务提交失败             |
| 20002 | 语音识别任务查询失败             |
| 20003 | 语音识别转换失败               |
| 20004 | 实时语音识别连接失败             |

---

## 2. 图片文字识别

### 2.1 POST /api/v1/ocr/recognize

传图片公网 URL，调用 GLM OCR 模型识别图片中的文字内容。服务端会根据图片尺寸自动切分为多块分别识别后合并（可通过参数关闭）。

**请求示例：**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/ocr/recognize \
  -H "Content-Type: application/json" \
  -d '{"image_url":"https://example.com/photo.png"}'
```

**请求参数（JSON Body）：**

| 字段            | 类型     | 必填  | 说明                                                |
| ------------- | ------ | --- | ------------------------------------------------- |
| image_url     | string | 是   | 图片公网 URL，支持 PNG / JPG / WEBP                      |

**响应示例（成功）：**

```json
{
  "code": 0,
  "message": "请求成功",
  "data": {
    "text": "这是图片中识别出的文字内容"
  }
}
```

**响应字段（data）：**

| 字段   | 类型     | 说明     |
| ---- | ------ | ------ |
| text | string | 识别出的文字 |

**错误示例：**

```json
{
  "code": 4001,
  "message": "参数有误",
  "data": null
}
```

### 2.2 POST /api/v1/ocr/recognize_upload

直接上传图片文件，调用 GLM OCR 模型识别文字内容。本接口不做自动切分，整张直接识别。

**请求示例：**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/ocr/recognize_upload \
  -F "file=@/path/to/photo.png"
```

**请求参数（multipart/form-data）：**

| 字段   | 类型   | 必填  | 说明                |
| ---- | ---- | --- | ----------------- |
| file | file | 是   | 图片文件，支持 PNG/JPG/JPEG |

**响应示例（成功）：**

```json
{
  "code": 0,
  "message": "请求成功",
  "data": {
    "text": "这是图片中识别出的文字内容"
  }
}
```

**响应字段（data）：**

| 字段   | 类型     | 说明     |
| ---- | ------ | ------ |
| text | string | 识别出的文字 |

**错误示例：**

```json
{
  "code": 4001,
  "message": "参数有误",
  "data": null
}
```

---

## 3. 语音转文本（非实时）

### 3.1 POST /api/v1/asr/transcribe

提交音频文件公网 URL，异步等待完成识别后返回全文及分句结果。

> **注意：** 该接口为同步等待模式，音频越大等待时间越长，最长等待约 10 分钟。音频限制：≤ 12 小时 / ≤ 2GB。

**请求示例：**

```bash
curl -X POST http://127.0.0.1:8000/api/v1/asr/transcribe \
  -H "Content-Type: application/json" \
  -d '{
    "file_url": "https://example.com/meeting.wav",
    "language_hints": ["zh"]
  }'
```

**请求参数（JSON Body）：**

| 字段             | 类型       | 必填  | 说明                            |
| -------------- | -------- | --- | ----------------------------- |
| file_url       | string   | 是   | 音频文件公网 URL                    |
| language_hints | []string | 否   | 语言提示，支持 `zh`/`en`/`ja`，不传自动识别 |

**响应示例（成功）：**

```json
{
  "code": 0,
  "message": "请求成功",
  "data": {
    "text": "Hello World这里是阿里巴巴语音实验室。",
    "duration_ms": 3834
  }
}
```

**响应字段（data）：**

| 字段          | 类型     | 说明       |
| ----------- | ------ | -------- |
| text        | string | 识别全文     |
| duration_ms | int    | 音频时长（毫秒） |

**错误示例：**

```json
{
  "code": 20001,
  "message": "语音识别任务提交失败",
  "data": null
}
```

---

## 4. 实时语音转文本（WebSocket）

### 4.1 GET /api/v1/asr/realtime

通过 WebSocket 协议实时识别语音流。客户端连接后发送二进制音频帧，服务端实时推送识别结果。

> 该接口需要先建立 WebSocket 连接，非普通 HTTP 请求。

**WebSocket 地址：**

```
ws://127.0.0.1:8000/api/v1/asr/realtime
```

**完整交互流程：**

```
客户端                          服务端
  |                              |
  |--- WebSocket 握手 --------->|
  |                              |
  |--- 初始化消息 (Text) ------->|
  |                              |
  |<-- task-started -------------|
  |                              |
  |--- 音频帧1 (Binary) ------->|
  |<-- result (中间结果) --------|
  |--- 音频帧2 (Binary) ------->|
  |<-- result (中间结果) --------|
  |--- 音频帧N (Binary) ------->|
  |<-- result (最终结果) --------|
  |                              |
  |--- 客户端断开连接 ---------->|
  |                              |
  |<-- task-finished ------------|
```

---

### 4.1.1 初始化消息（客户端 → 服务端）

连接建立后**必须**首条发送一条 JSON 文本消息，指定音频参数。

**消息格式：**

```json
{
  "format": "pcm",
  "sample_rate": 16000,
  "language_hints": ["zh"]
}
```

**参数说明：**

| 字段             | 类型       | 必填  | 说明                                                            |
| -------------- | -------- | --- | ------------------------------------------------------------- |
| format         | string   | 是   | 音频格式：`pcm` / `wav` / `mp3` / `opus` / `speex` / `aac` / `amr` |
| sample_rate    | int      | 是   | 采样率（Hz）。8k 模型仅支持 `8000`，其他仅支持 `16000`                         |
| language_hints | []string | 否   | 语言提示，支持 `zh` / `en` / `ja`，不传自动识别。仅取数组首个值                     |

---

### 4.1.2 音频帧（客户端 → 服务端）

初始化成功后，所有后续消息均以**二进制帧**发送音频数据。

**要求：**

| 项目   | 说明                        |
| ---- | ------------------------- |
| 声道   | 单声道（mono）                 |
| 编码   | PCM 16bit 小端序（其他格式对应原始编码） |
| 帧大小  | 建议每帧 4096 bytes           |
| 发送方式 | 连续不间断发送，无需间隔              |

---

### 4.1.3 服务端推送事件

服务端始终以 JSON 文本帧推送事件。

#### task-started（任务启动）

初始化成功后返回，之后可开始发送音频。

```json
{
  "event": "task-started",
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

#### result（识别结果）

持续推送识别文本，随识别过程不断更新。

```json
{
  "event": "result",
  "text": "今天天气真不错。"
}
```

**字段说明：**

| 字段    | 类型     | 说明                |
| ----- | ------ | ----------------- |
| event | string | 事件类型，固定为 `result` |
| text  | string | 当前识别到的完整句子文本（含标点） |

#### task-finished（任务完成）

```json
{
  "event": "task-finished"
}
```

收到后连接即将关闭，无需再发送数据。

#### task-failed（任务失败）

```json
{
  "event": "task-failed",
  "code": "CLIENT_ERROR",
  "message": "request timeout after 23 seconds."
}
```

| 字段      | 类型     | 说明                |
| ------- | ------ | ----------------- |
| event   | string | 固定为 `task-failed` |
| code    | string | 错误类型              |
| message | string | 错误描述              |

#### error（连接异常）

```json
{
  "event": "error",
  "message": "connect to upstream failed"
}
```

---


## 附录：接口速查

| 方法   | 路径                                | 协议        | 说明             |
| ---- | --------------------------------- | --------- | -------------- |
| POST | `/api/v1/ocr/recognize`           | HTTP      | 图片文字识别（URL）    |
| POST | `/api/v1/ocr/recognize_upload`    | HTTP      | 图片文字识别（上传文件）   |
| POST | `/api/v1/asr/transcribe`          | HTTP      | 音频文件转文本（同步）    |
| GET  | `/api/v1/asr/realtime`            | WebSocket | 实时语音识别流        |
| GET  | `/swagger/*any`                   | HTTP      | Swagger 文档     |
