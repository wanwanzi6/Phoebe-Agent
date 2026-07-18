# Phoebe Agent — 个人 AI 助手

基于 Go 语言构建的通用个人 AI 助手，核心采用 LLM Agent 编排引擎 + 可插拔 Skill 插件系统。

## 系统架构

```
┌─ 前端 ──────────────────────────────────────────┐
│  React 19 · TypeScript · Vite 6 · Tailwind CSS  │
└────────────────────┬────────────────────────────┘
                     │ HTTP / SSE 流式
┌─ 后端 ─────────────┼────────────────────────────┐
│  ┌─────────────────┴──────────────────────┐     │
│  │          Gin HTTP 层                    │     │
│  │  对话 · 流式 · 上传 · Skills 管理 API  │     │
│  └─────────────────┬──────────────────────┘     │
│  ┌─────────────────┴──────────────────────┐     │
│  │       Eino AI 编排层                    │     │
│  │  ┌──────────────────────────────────┐  │     │
│  │  │  ChatPipeline (DAG 有向无环图)    │  │     │
│  │  │  RAG 检索 → Prompt 组装 → ReAct  │  │     │
│  │  └──────────────────────────────────┘  │     │
│  │  ┌──────────────────────────────────┐  │     │
│  │  │  Plan-Execute-Replan             │  │     │
│  │  │  多步复杂任务分解与执行           │  │     │
│  │  └──────────────────────────────────┘  │     │
│  │  ┌──────────────────────────────────┐  │     │
│  │  │  Knowledge Index Pipeline        │  │     │
│  │  │  文件 → 分块 → 向量化 → Milvus   │  │     │
│  │  └──────────────────────────────────┘  │     │
│  └─────────────────┬──────────────────────┘     │
│  ┌─────────────────┴──────────────────────┐     │
│  │         Skills 注册中心                 │     │
│  │  知识库 · 搜索 · 天气 · 笔记 · 时间    │     │
│  └────────────────────────────────────────┘     │
└─────────────────────────────────────────────────┘
```

## 核心能力

### AI 流水线

| 流水线 | 说明 |
|--------|------|
| **ChatPipeline** | 基于 DAG 的对话流程：RAG 检索 → Prompt 组装 → ReAct Agent 工具调用。支持同步和 SSE 流式两种响应模式。 |
| **Plan-Execute-Replan** | 复杂多步任务拆解。LLM 先规划子任务，逐步执行工具调用，执行后反思并修正计划，循环直到完成。 |
| **Knowledge Index** | 文档入库流水线：加载文件 (MD/TXT/PDF) → Markdown 标题分块 → DashScope 向量化 → Milvus 向量库索引。 |

### Skills 插件系统

可插拔的能力模块，支持运行时动态开关：

| Skill | 工具 | 说明 |
|-------|------|------|
| `knowledge` | — (图层面 RAG) | 从上传的个人文档中检索信息 |
| `web` | DuckDuckGo 搜索 | 搜索互联网获取实时信息 |
| `weather` | wttr.in API | 查询全球任意城市的实时天气 |
| `notes` | 本地文件存储 | 创建、阅读、列出和删除个人笔记 |
| `time` | 系统时间 | 获取当前日期和时间 |

**渐进式披露**：助手不会一次性列出所有能力，而是根据用户的问题上下文，自然地展现相关技能。

### API 接口

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/api/chat` | 同步对话 |
| `POST` | `/api/chat_stream` | SSE 流式对话 |
| `POST` | `/api/upload` | 上传文件到知识库 |
| `POST` | `/api/ai_ops` | 复杂任务 (plan-execute-replan) |
| `GET` | `/api/skills` | 获取所有 Skill 列表及状态 |
| `POST` | `/api/skills/enable` | 启用 Skill |
| `POST` | `/api/skills/disable` | 禁用 Skill |

## 技术栈

### 后端

| 层 | 技术 |
|----|------|
| 语言 | Go 1.24 |
| HTTP 框架 | Gin |
| AI 编排 | CloudWeGo Eino (Graph DAG, ReAct Agent) |
| LLM | DeepSeek V3 (双模式：快速推理 + 深度思考) |
| 向量嵌入 | DashScope text-embedding-v4 |
| 向量数据库 | Milvus |
| 配置管理 | YAML (gopkg.in/yaml.v3) |

### 前端

| 层 | 技术 |
|----|------|
| UI 框架 | React 19 |
| 语言 | TypeScript |
| 构建工具 | Vite 6 |
| 样式 | Tailwind CSS 4 |
| 路由 | React Router v7 |

## 快速开始

### 环境要求

- Go 1.24+
- Node.js 22+
- Milvus（向量数据库，运行在 localhost:19530）
- LLM API Key（DeepSeek / OpenAI 兼容）

### 配置

编辑 `manifest/config/config.yaml`：

```yaml
ds_think_chat_model:
  api_key: "your-api-key"
  base_url: "https://ark.cn-beijing.volces.com/api/v3"
  model: "deepseek-v3-2-terminus"

ds_quick_chat_model:
  api_key: "your-api-key"
  base_url: "https://ark.cn-beijing.volces.com/api/v3"
  model: "deepseek-v3-2-terminus"

doubao_embedding_model:
  api_key: "your-embedding-api-key"
  base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"
  model: "text-embedding-v4"

file_dir: "./docs"
```

### 启动后端

```bash
go run main.go
```

服务运行在 `http://localhost:6872`。

### 启动前端

```bash
cd frontend
npm install
npm run dev
```

前端运行在 `http://localhost:3000`，自动代理 `/api` 到后端。

## 项目结构

```
├── main.go                          # 入口，Gin 服务
├── manifest/config/config.yaml      # 配置
├── api/chat/v1/                     # API 请求/响应类型定义
├── internal/
│   ├── ai/
│   │   ├── agent/
│   │   │   ├── chat_pipeline/       # RAG + ReAct 对话 DAG
│   │   │   ├── knowledge_index_pipeline/  # 文档 → 向量流水线
│   │   │   └── plan_execute_replan/ # 复杂任务 Agent
│   │   ├── skill/                   # Skill 插件系统
│   │   │   ├── skill.go             # 注册中心 & Skill 定义
│   │   │   └── builtin/             # 内置 Skills
│   │   ├── models/                  # LLM 客户端配置
│   │   ├── embedder/                # 向量嵌入客户端
│   │   ├── indexer/                 # Milvus 索引器
│   │   ├── retriever/               # Milvus 检索器
│   │   └── loader/                  # 文件加载器
│   ├── controller/chat/             # HTTP 控制器
│   └── logic/sse/                   # SSE 流式服务
├── utility/
│   ├── config/                      # 配置加载
│   ├── middleware/                   # Gin 中间件
│   ├── mem/                         # 对话记忆
│   ├── client/                      # Milvus 客户端
│   ├── common/                      # 公共常量
│   └── log_call_back/               # Eino 日志回调
└── frontend/                        # React SPA
    └── src/
        ├── api/                     # API 请求封装
        ├── components/              # UI 组件
        └── pages/                   # 页面路由
```

## 关键设计

1. **Skill 插件系统** — 所有 Agent 能力按 Skill 组织，每个 Skill 封装了工具集 + 系统提示词。支持运行时动态开关，新增能力无需修改核心代码。

2. **图编排 AI 流水线** — 基于 CloudWeGo Eino 的 `compose.Graph`，对话流程建模为有向无环图（DAG），RAG 检索与用户输入并行处理，最终汇入 ReAct Agent。

3. **渐进式披露** — 助手不会一次性罗列全部能力，而是根据对话上下文自然展现相关技能，避免信息过载。

4. **SSE 流式响应** — 对话响应通过 Server-Sent Events 逐 token 推送，提供实时交互体验。
