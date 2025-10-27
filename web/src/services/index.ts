import { conversationApi, qaApi, handleStreamResponse } from '../api'
import { Message, Conversation } from '../types'
import { formatLocalTime, generateId, generateConversationTitle } from '../utils'
import { ERROR_MESSAGES } from '../constants'

/**
 * 会话服务
 */
export class ConversationService {
  private userId: string

  constructor(userId: string) {
    this.userId = userId
  }

  /**
   * 获取会话列表
   */
  async getConversations(): Promise<Conversation[]> {
    try {
      return await conversationApi.getConversations(this.userId)
    } catch (error) {
      console.error(ERROR_MESSAGES.CONVERSATION_LOAD_ERROR, error)
      throw error
    }
  }

  /**
   * 创建新会话
   */
  async createConversation(title: string): Promise<Conversation> {
    try {
      const data = await conversationApi.createConversation(this.userId, title)
      return {
        id: data.id,
        title: data.title,
        user_id: data.user_id,
        created_at: data.created_at
      }
    } catch (error) {
      console.error(ERROR_MESSAGES.CONVERSATION_CREATE_ERROR, error)
      throw error
    }
  }

  /**
   * 删除会话
   */
  async deleteConversation(conversationId: string): Promise<void> {
    try {
      await conversationApi.deleteConversation(this.userId, conversationId)
    } catch (error) {
      console.error(ERROR_MESSAGES.CONVERSATION_DELETE_ERROR, error)
      throw error
    }
  }

  /**
   * 获取会话消息
   */
  async getConversationMessages(conversationId: string): Promise<Message[]> {
    try {
      const data = await conversationApi.getConversationMessages(this.userId, conversationId)
      // 适配后端返回的schema.Message格式，支持role字段
      return data.map((msg: any) => ({
        id: msg.id || generateId(),
        content: msg.content || msg.MessageContent || '',
        isUser: msg.is_user || (msg.role === 'user') || (msg.message_role === 'user') || (msg.Role === 'user') || false,
        timestamp: formatLocalTime(msg.created_at || msg.timestamp || new Date().toISOString())
      }))
    } catch (error) {
      console.error(ERROR_MESSAGES.MESSAGE_LOAD_ERROR, error)
      throw error
    }
  }

  /**
   * 根据内容生成会话标题
   */
  generateTitleFromContent(content: string): string {
    return generateConversationTitle(content)
  }
}

/**
 * 问答服务
 */
export class QAService {
  private userId: string
  private conversationId: string

  constructor(userId: string, conversationId: string) {
    this.userId = userId
    this.conversationId = conversationId
  }

  /**
   * 发送问题（非流式）
   */
  async askQuestion(question: string): Promise<{ answer: string }> {
    try {
      const response = await qaApi.askQuestion(this.userId, this.conversationId, question)
      
      if (response instanceof Response) {
        const jsonResult = await response.json()
        if (jsonResult.success && jsonResult.data?.answer) {
          return { answer: jsonResult.data.answer }
        }
        throw new Error(jsonResult.error || '响应格式错误')
      }
      
      return response
    } catch (error) {
      throw new Error(error instanceof Error ? error.message : ERROR_MESSAGES.UNKNOWN_ERROR)
    }
  }

  /**
   * 发送问题（流式）
   */
  async askQuestionStream(
    question: string,
    onContent: (content: string) => void,
    onTitle: (title: string) => void,
    onComplete: () => void,
    onError: (error: string) => void
  ): Promise<void> {
    try {
      const response = await qaApi.askQuestionStream(this.userId, this.conversationId, question)
      
      if (!response.body) {
        throw new Error('响应体为空')
      }

      await handleStreamResponse(response, onContent, onTitle, onComplete, onError)
    } catch (error) {
      throw new Error(error instanceof Error ? error.message : ERROR_MESSAGES.UNKNOWN_ERROR)
    }
  }
}

/**
 * 消息服务
 */
export class MessageService {
  /**
   * 创建用户消息
   */
  static createUserMessage(content: string): Message {
    return {
      id: generateId(),
      content,
      isUser: true,
      timestamp: formatLocalTime(new Date().toISOString())
    }
  }

  /**
   * 创建助手消息
   */
  static createAssistantMessage(content: string, isStreaming: boolean = false): Message {
    return {
      id: generateId(),
      content,
      isUser: false,
      isStreaming,
      timestamp: formatLocalTime(new Date().toISOString())
    }
  }

  /**
   * 创建错误消息
   */
  static createErrorMessage(error: string): Message {
    return {
      id: generateId(),
      content: `错误: ${error}`,
      isUser: false,
      isStreaming: false,
      timestamp: formatLocalTime(new Date().toISOString())
    }
  }
}