import React from 'react'
import { Message } from '../../types'
import { MessageItem } from '../message/MessageItem'
import { LoadingMessage } from '../message/LoadingMessage'
import { WelcomeMessage } from '../message/WelcomeMessage'

interface MessageListProps {
  messages: Message[]
  isLoading: boolean
  isLoadingMessages: boolean
  isStreaming: boolean
  currentConversationId: string | null
  onCreateConversation: () => void
  messagesEndRef?: React.RefObject<HTMLDivElement>
}

/**
 * 消息列表组件
 */
export const MessageList: React.FC<MessageListProps> = ({
  messages,
  isLoading,
  isLoadingMessages,
  isStreaming,
  currentConversationId,
  onCreateConversation,
  messagesEndRef
}) => {
  if (isLoadingMessages) {
    return (
      <div className="loading-messages">
        <div className="loading-spinner"></div>
        <span>加载消息中...</span>
      </div>
    )
  }

  if (messages.length > 0) {
    return (
      <div className="message-list">
        <div className="message-list-content">
          {messages.map((message) => (
            <MessageItem key={message.id} message={message} />
          ))}
          {isLoading && !isStreaming && <LoadingMessage />}
          <div ref={messagesEndRef} style={{ height: '1px', visibility: 'hidden' }} />
        </div>
      </div>
    )
  }

  if (currentConversationId) {
    return (
      <div className="empty-conversation">
        <div className="empty-icon">💭</div>
        <h3>开始对话</h3>
        <p>输入您的问题，AI助手将为您提供帮助</p>
        <div ref={messagesEndRef} style={{ height: '1px', visibility: 'hidden' }} />
      </div>
    )
  }

  return <WelcomeMessage onCreateConversation={onCreateConversation} />
}