# RAG Demo 项目架构图和LLM调用链

## 项目架构图

```mermaid
graph TB
    subgraph "前端层 (Frontend)"
        UI[Web界面<br/>React + Vite]
        UI -->|HTTP请求| API
    end

    subgraph "API层 (Backend)"
        API[Gin Web服务器<br/>路由处理]
        API --> Handler
    end

    subgraph "业务逻辑层 (Business Logic)"
        Handler[请求处理器<br/>KnowledgeHandler]
        Handler --> Service
        Service[知识服务<br/>KnowledgeService]
        Service --> LLM
    end

    subgraph "LLM服务层 (LLM Service)"
        LLM[LLM客户端<br/>Agent]
        LLM -->|工具调用| MCP
        LLM -->|直接生成| LLM_API
    end

    subgraph "MCP服务层 (MCP Service)"
        MCP[MCP客户端<br/>MCPClient]
        MCP -->|调用工具| MCP_Server
    end

    subgraph "外部服务 (External Services)"
        LLM_API[LLM API<br/>DeepSeek/OpenAI]
        MCP_Server[MCP Server<br/>工具提供者]
    end

    subgraph "配置层 (Configuration)"
        Config[配置管理<br/>Config]
        Config -->|配置信息| LLM
        Config -->|配置信息| MCP
    end

    %% 样式定义
    classDef frontend fill:#e1f5fe
    classDef backend fill:#f3e5f5
    classDef business fill:#e8f5e9
    classDef llm fill:#fff3e0
    classDef mcp fill:#fce4ec
    classDef external fill:#f1f8e9
    classDef config fill:#e0f2f1

    class UI frontend
    class API backend
    class Handler,Service business
    class LLM llm
    class MCP mcp
    class LLM_API,MCP_Server external
    class Config config
```

## LLM调用链

### 1. 普通问答流程 (非流式)

```mermaid
sequenceDiagram
    participant U as 用户
    participant UI as 前端界面
    participant H as KnowledgeHandler
    participant S as KnowledgeService
    participant L as Agent
    participant M as MCPClient
    participant LS as LLM API
    participant MS as MCP Server

    U->>UI: 输入问题
    UI->>H: POST /api/v1/ask
    H->>S: AskQuestion(question)
    S->>L: GenerateAnswerWithTools(question)
    
    Note over L: 获取可用工具
    L->>M: ListTools()
    M->>MS: tools/list
    MS-->>M: 返回工具列表
    M-->>L: 返回工具列表
    
    Note over L: 构建消息并调用LLM
    L->>LS: 发送消息和工具列表
    LS-->>L: 返回响应
    
    alt 需要调用工具
        Note over L: 解析工具调用
        L->>M: CallTool(toolName, arguments)
        M->>MS: tools/call
        MS-->>M: 返回工具结果
        M-->>L: 返回工具结果
        
        Note over L: 再次调用LLM生成最终回答
        L->>LS: 发送更新后的消息历史
        LS-->>L: 返回最终回答
    end
    
    L-->>S: 返回回答
    S-->>H: 返回回答
    H-->>UI: 返回JSON响应
    UI-->>U: 显示回答
```

### 2. 流式问答流程

```mermaid
sequenceDiagram
    participant U as 用户
    participant UI as 前端界面
    participant H as KnowledgeHandler
    participant S as KnowledgeService
    participant L as Agent
    participant M as MCPClient
    participant LS as LLM API
    participant MS as MCP Server

    U->>UI: 输入问题
    UI->>H: POST /api/v1/ask/stream
    H->>S: AskQuestionStream(question, callback)
    S->>L: GenerateAnswerWithToolsStream(question, callback)
    
    Note over L: 获取可用工具
    L->>M: ListTools()
    M->>MS: tools/list
    MS-->>M: 返回工具列表
    M-->>L: 返回工具列表
    
    Note over L: 构建消息并流式调用LLM
    L->>LS: 发送消息和工具列表 (流式)
    
    loop 流式接收响应
        LS-->>L: 返回流式响应块
        Note over L: 累积内容并检查工具调用
    end
    
    alt 需要调用工具
        Note over L: 解析工具调用
        L->>M: CallTool(toolName, arguments)
        M->>MS: tools/call
        MS-->>M: 返回工具结果
        M-->>L: 返回工具结果
        
        Note over L: 流式生成最终回答
        L->>LS: 发送更新后的消息历史 (流式)
        
        loop 流式接收最终回答
            LS-->>L: 返回流式响应块
            Note over L: 调用callback发送内容
            L-->>S: callback(content)
            S-->>H: 通过channel发送内容
            H-->>UI: SSE流式响应
            UI-->>U: 实时显示回答
        end
    else 不需要调用工具
        Note over L: 直接流式返回内容
        loop 流式接收回答
            LS-->>L: 返回流式响应块
            Note over L: 调用callback发送内容
            L-->>S: callback(content)
            S-->>H: 通过channel发送内容
            H-->>UI: SSE流式响应
            UI-->>U: 实时显示回答
        end
    end
```

## 核心组件说明

### 1. 前端组件
- **Web界面**: 基于React + Vite构建的用户界面
- **功能**: 提供聊天界面，支持普通和流式两种响应模式

### 2. 后端组件
- **Gin Web服务器**: 提供HTTP API服务
- **KnowledgeHandler**: 处理知识问答请求，支持普通和流式响应
- **KnowledgeService**: 封装知识问答业务逻辑

### 3. LLM服务组件
- **Agent**: LLM客户端，负责与LLM API交互
- **功能**: 
  - 获取MCP工具列表
  - 调用LLM生成回答
  - 处理工具调用
  - 支持普通和流式响应

### 4. MCP服务组件
- **MCPClient**: MCP客户端，负责与MCP Server交互
- **功能**:
  - 初始化MCP连接
  - 获取可用工具列表
  - 调用指定工具
  - 管理工具调用结果

### 5. 外部服务
- **LLM API**: DeepSeek/OpenAI等大语言模型API
- **MCP Server**: 提供各种工具的服务器

## 数据流说明

1. **用户输入**: 用户在前端界面输入问题
2. **API请求**: 前端发送HTTP请求到后端API
3. **业务处理**: 后端处理器调用知识服务处理问题
4. **LLM交互**: 知识服务通过LLM客户端与LLM API交互
5. **工具调用**: 如果需要，LLM客户端通过MCP客户端调用外部工具
6. **结果返回**: 处理结果逐层返回，最终显示给用户

## 关键特性

1. **双模式支持**: 支持普通和流式两种响应模式
2. **工具集成**: 通过MCP协议集成各种外部工具
3. **模块化设计**: 各组件职责清晰，便于扩展和维护
4. **实时交互**: 流式响应提供更好的用户体验