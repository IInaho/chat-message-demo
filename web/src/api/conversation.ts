import { 
  Conversation, 
  CreateConversationRequest,
  CreateConversationResponse
} from '../types'
import { createApiRequest, handleApiResponse } from './config'

/**
 * 会话API
 */
export const conversationApi = {
  /**
   * 获取会话列表
   */
  async getConversations(userId: string): Promise<Conversation[]> {
    const response = await createApiRequest('/api/v1/conversations', {
      method: 'GET',
    }, userId)
    
    return handleApiResponse<Conversation[]>(response)
  },

  /**
   * 创建新会话
   */
  async createConversation(
    userId: string,
    title: string
  ): Promise<CreateConversationResponse> {
    const requestBody: CreateConversationRequest = { title }
    
    const response = await createApiRequest('/api/v1/conversations', {
      method: 'POST',
      body: JSON.stringify(requestBody),
    }, userId)
    
    return handleApiResponse<CreateConversationResponse>(response)
  },

  /**
   * 删除会话
   */
  async deleteConversation(userId: string, conversationId: string): Promise<void> {
    const response = await createApiRequest(
      `/api/v1/conversations/${conversationId}`,
      {
        method: 'DELETE',
      },
      userId
    )
    
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`)
    }
  },

  /**
   * 获取会话消息
   */
  async getConversationMessages(
    userId: string,
    conversationId: string
  ): Promise<any[]> {
    const response = await createApiRequest(
      `/api/v1/conversations/${conversationId}/messages`,
      {
        method: 'GET',
      },
      userId
    )
    
    return handleApiResponse<any[]>(response)
  },
}