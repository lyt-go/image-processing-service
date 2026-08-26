# 图片处理服务（Image Processing Service）

纯 Go 标准库实现的图片处理后端服务，提供图片登记、处理任务、处理预设、水印模板、处理记录与标签管理等能力。零第三方依赖，开箱即跑。

## 运行方式

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR / MAX_PAGE_SIZE / LOG_LEVEL 环境变量覆盖
```

## 目录结构

```
origin/
├── cmd/server/main.go        # 入口：配置加载、依赖装配、优雅关闭
├── internal/
│   ├── app/                  # 依赖装配 store -> service -> handler
│   ├── config/               # 环境变量配置
│   ├── model/                # 领域模型（6 实体）+ 校验 + 状态机
│   ├── store/                # Store 接口 + 内存实现
│   ├── service/              # 业务逻辑 + 统计
│   └── handler/              # 路由 + 中间件 + 每实体 handler
└── pkg/
    ├── httpx/                # 统一响应、分页、JSON 解析
    ├── idgen/                # Hex ID 生成
    └── logger/               # 分级日志
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/images` | 登记图片 |
| GET | `/api/images` | 分页查询图片（format/status/keyword 筛选） |
| GET | `/api/images/{id}` | 获取图片详情 |
| PUT | `/api/images/{id}` | 更新图片信息 |
| POST | `/api/images/{id}/archive` | 归档图片 |
| DELETE | `/api/images/{id}` | 删除图片 |
| POST | `/api/tasks` | 创建处理任务 |
| GET | `/api/tasks` | 分页查询任务（image_id/status/operation 筛选） |
| GET | `/api/tasks/{id}` | 获取任务详情 |
| POST | `/api/tasks/{id}/transition` | 推进任务状态机（pending→running→success/failed） |
| DELETE | `/api/tasks/{id}` | 删除任务 |
| POST | `/api/presets` | 创建处理预设 |
| GET | `/api/presets` | 分页查询预设 |
| GET | `/api/presets/{id}` | 获取预设详情 |
| PUT | `/api/presets/{id}` | 更新预设 |
| DELETE | `/api/presets/{id}` | 删除预设 |
| POST | `/api/watermarks` | 创建水印模板 |
| GET | `/api/watermarks` | 分页查询水印 |
| GET | `/api/watermarks/{id}` | 获取水印详情 |
| PUT | `/api/watermarks/{id}` | 更新水印 |
| POST | `/api/watermarks/{id}/toggle` | 启停水印 |
| DELETE | `/api/watermarks/{id}` | 删除水印 |
| POST | `/api/records` | 追加处理记录 |
| GET | `/api/records` | 分页查询处理记录 |
| GET | `/api/records/{id}` | 获取记录详情 |
| DELETE | `/api/records/{id}` | 删除记录 |
| POST | `/api/tags` | 创建标签 |
| GET | `/api/tags` | 分页查询标签 |
| GET | `/api/tags/{id}` | 获取标签详情 |
| PUT | `/api/tags/{id}` | 更新标签 |
| DELETE | `/api/tags/{id}` | 删除标签 |
| GET | `/api/stats/overview` | 全局统计概览 |

## 统一响应

```json
{"code":0,"message":"ok","data":{...}}
```

错误码映射：校验失败 → 400，记录不存在 → 404，冲突 → 409，其它 → 500。

## 核心业务闭环

1. 登记图片（`POST /api/images`）。
2. 针对图片创建处理任务（`POST /api/tasks`），任务初始为 `pending`。
3. 通过 `POST /api/tasks/{id}/transition` 依次推进 `running → success/failed`，状态机保证合法流转。
4. 处理结果通过 `POST /api/records` 落审计记录。
5. 查询 `GET /api/stats/overview` 查看全局统计。
