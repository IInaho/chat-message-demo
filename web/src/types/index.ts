// 消息类型定义
export interface Message {
  id: string | number
  content: string
  isUser: boolean
  isStreaming?: boolean
  timestamp: string
}

// 会话类型定义
export interface Conversation {
  id: string
  title: string
  user_id: string
  created_at: string
  updated_at?: string
}

// API响应类型
export interface ApiResponse<T = any> {
  success: boolean
  data?: T
  error?: string
  message?: string
}

// 创建会话请求
export interface CreateConversationRequest {
  title: string
}

// 创建会话响应
export interface CreateConversationResponse {
  id: string
  title: string
  user_id: string
  created_at: string
}

// 消息记录类型
export interface MessageRecord {
  id: string
  conversation_id: string
  content: string
  is_user: boolean
  created_at: string
}

// 用户配置
export interface UserConfig {
  id: string
  name?: string
  preferences?: Record<string, any>
}

// 流式消息数据
export interface StreamMessageData {
  type: 'content' | 'done' | 'error' | 'title'
  content?: string
  title?: string
  event?: string
}

// 错误类型
export interface AppError {
  message: string
  code?: string
  details?: any
}