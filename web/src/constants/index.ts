// 应用常量
export const APP_CONSTANTS = {
  // 本地存储键名
  STORAGE_KEYS: {
    STREAM_MODE: 'streamMode',
    USER_ID: 'userId'
  },
  
  // 默认用户ID
  DEFAULT_USER_ID: 'user_123',
  
  // API配置
  API: {
    BASE_URL: '/api',
    TIMEOUT: 30000
  },
  
  // UI配置
  UI: {
    // 自动滚动阈值（距离底部多少像素内自动滚动）
    SCROLL_THRESHOLD: 100,
    // 加载状态延迟（毫秒）
    LOADING_DELAY: 300
  }
} as const

// 错误消息
export const ERROR_MESSAGES = {
  NETWORK_ERROR: '网络错误，请检查网络连接',
  SERVER_ERROR: '服务器错误，请稍后重试',
  UNKNOWN_ERROR: '未知错误',
  CONVERSATION_LOAD_ERROR: '加载会话失败',
  MESSAGE_LOAD_ERROR: '加载消息失败',
  CONVERSATION_CREATE_ERROR: '创建会话失败',
  CONVERSATION_DELETE_ERROR: '删除会话失败',
  QUESTION_SUBMIT_ERROR: '提交问题失败'
} as const

// 成功消息
export const SUCCESS_MESSAGES = {
  CONVERSATION_CREATED: '会话创建成功',
  CONVERSATION_DELETED: '会话删除成功'
} as const

// 默认文本
export const DEFAULT_TEXTS = {
  NEW_CONVERSATION: '新会话',
  EMPTY_TITLE: '无标题',
  WELCOME_TITLE: '欢迎使用智能对话助手',
  WELCOME_SUBTITLE: '点击下方按钮创建新会话开始对话',
  CREATE_CONVERSATION: '创建新会话',
  START_CONVERSATION: '开始对话',
  INPUT_PLACEHOLDER: '请输入您的问题...',
  INPUT_PLACEHOLDER_NO_CONVERSATION: '请先创建或选择一个会话',
  THINKING: '思考中...',
  TYPING: '正在输入...',
  LOADING_CONVERSATIONS: '加载中...',
  LOADING_MESSAGES: '加载消息中...',
  NO_CONVERSATIONS: '暂无会话记录',
  NO_CONVERSATIONS_COLLAPSED: '无会话',
  CREATE_NEW_CONVERSATION_HINT: '点击上方按钮创建新会话'
} as const