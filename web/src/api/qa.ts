import { createApiRequest, handleApiResponse } from './config'

/**
 * 问答API
 */
export const qaApi = {
  /**
   * 发送问题（非流式）
   */
  async askQuestion(
    userId: string,
    conversationId: string,
    question: string
  ): Promise<{ answer: string }> {
    const response = await createApiRequest('/api/v1/ask', {
      method: 'POST',
      body: JSON.stringify({ question }),
      headers: {
        'X-Conversation-ID': conversationId,
      },
    }, userId)
    
    return handleApiResponse<{ answer: string }>(response)
  },

  /**
   * 发送问题（流式）
   */
  async askQuestionStream(
    userId: string,
    conversationId: string,
    question: string
  ): Promise<Response> {
    return createApiRequest('/api/v1/ask/stream', {
      method: 'POST',
      body: JSON.stringify({ question }),
      headers: {
        'X-Conversation-ID': conversationId,
      },
    }, userId)
  },
}